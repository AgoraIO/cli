package cli

import (
	"bufio"
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	apiBaseURL           = "https://agora-cli.agora.io"
	apiBaseURLCN         = "https://cli-cn.agora.io"
	oauthBaseURL         = "https://sso2.agora.io"
	oauthBaseURLCN       = "https://sso.shengwang.cn"
	defaultOAuthClientID = "agora_web_cli"
	defaultOAuthScope    = "basic_info,console"
)

func (a *App) login(noBrowser bool, region, source string, progress progressEmitter) (map[string]any, error) {
	loginRegion, err := normalizeLoginRegion(region)
	if err != nil {
		return nil, err
	}

	config := a.oauthConfigForRegion(loginRegion)
	pair, err := generatePKCE()
	if err != nil {
		return nil, err
	}
	state, err := randomToken(24)
	if err != nil {
		return nil, err
	}
	timeout := 120 * time.Second
	if raw := strings.TrimSpace(a.env["AGORA_LOGIN_TIMEOUT_MS"]); raw != "" {
		parsed, err := strconv.Atoi(raw)
		if err != nil || parsed <= 0 {
			return nil, errors.New("AGORA_LOGIN_TIMEOUT_MS must be a positive number.")
		}
		timeout = time.Duration(parsed) * time.Millisecond
	}
	callback, err := waitForOAuthCallbackWithPage(state, timeout, callbackPageConfig{
		Region: loginRegion,
	})
	if err != nil {
		return nil, err
	}
	defer callback.Close()
	u, _ := url.Parse(config.AuthorizeURL)
	q := u.Query()
	if source != "" {
		q.Set("utm_source", source)
		q.Set("utm_medium", "referral")
		q.Set("utm_campaign", "connector")
		q.Set("utm_content", "cli_login_v1")
	}
	q.Set("response_type", "code")
	q.Set("client_id", config.ClientID)
	q.Set("redirect_uri", callback.RedirectURI)
	q.Set("scope", config.Scope)
	q.Set("state", state)
	q.Set("code_challenge", pair.CodeChallenge)
	q.Set("code_challenge_method", "S256")
	u.RawQuery = q.Encode()
	fmt.Fprintf(os.Stderr, "Open this URL to continue login:\n%s\n", u.String())
	if !noBrowser && a.env["AGORA_BROWSER_AUTO_OPEN"] != "0" {
		if !openBrowser(u.String()) {
			fmt.Fprintln(os.Stderr, "Browser did not open automatically. Copy the URL above or re-run with --no-browser.")
		}
	}
	progress.emit("oauth:waiting", "Waiting for browser callback", map[string]any{"loginUrl": u.String(), "redirectUri": callback.RedirectURI, "timeoutMs": int(timeout / time.Millisecond)})
	payload, err := callback.Wait()
	if err != nil {
		return nil, err
	}
	completeWithError := func(authErr error) (map[string]any, error) {
		_ = callback.Complete(authErr)
		return nil, authErr
	}
	progress.emit("oauth:received", "Authorization code received; exchanging for token", nil)
	token, err := a.exchangeAuthorizationCode(config.TokenURL, config.ClientID, payload.Code, pair.CodeVerifier, callback.RedirectURI)
	if err != nil {
		return completeWithError(err)
	}
	if err := saveSession(a.env, token); err != nil {
		return completeWithError(err)
	}
	if err := a.resetSessionRuntimeState(loginRegion); err != nil {
		return completeWithError(err)
	}
	progress.emit("oauth:complete", "Session stored", nil)
	if err := callback.CompleteSuccess(oauthSuccessDataForSession(token)); err != nil {
		return nil, err
	}
	return map[string]any{"action": "login", "expiresAt": token.ExpiresAt, "region": loginRegion, "scope": token.Scope, "status": "authenticated"}, nil
}

func (a *App) resetSessionRuntimeState(loginRegion string) error {
	// Rebuild the session-scoped runtime context from scratch using the
	// region resolved at login time (the same value that selected the OAuth
	// host), so the persisted region can never disagree with the control
	// plane that issued the token.
	rebuilt := projectContext{
		CurrentProjectID:   nil,
		CurrentProjectName: nil,
		CurrentRegion:      loginRegion,
	}
	if err := saveContext(a.env, rebuilt); err != nil {
		return err
	}

	// Logging in (or switching regions) discards the previous project
	// selection and cached project list so a freshly authenticated session
	// never routes commands or tab-completion through stale control-plane
	// state. config.json and logs are intentionally left untouched.
	_ = clearProjectListCache(a.env)
	return nil
}

func (a *App) logout() (map[string]any, error) {
	cleared, err := clearSession(a.env)
	if err != nil {
		return nil, err
	}
	if err := clearContext(a.env); err != nil {
		return nil, err
	}
	// The on-disk completion cache assumes an active session; once the
	// user is logged out it would be misleading to keep serving cached
	// project names from a previous identity.
	_ = clearProjectListCache(a.env)
	return map[string]any{"action": "logout", "clearedSession": cleared, "status": "logged-out"}, nil
}

func (a *App) authStatus() (map[string]any, error) {
	s, err := loadSession(a.env)
	if err != nil {
		return nil, err
	}
	if s == nil {
		return map[string]any{"action": "status", "authenticated": false, "expiresAt": nil, "scope": nil, "status": "unauthenticated"}, nil
	}
	return map[string]any{
		"action":        "status",
		"authenticated": true,
		"expiresAt":     s.ExpiresAt,
		"region":        a.authRegion(),
		"scope":         s.Scope,
		"status":        "authenticated",
	}, nil
}

type oauthConfig struct {
	AuthorizeURL string
	TokenURL     string
	ClientID     string
	Scope        string
}

func (a *App) oauthConfigForRegion(region string) oauthConfig {
	base := strings.TrimRight(a.oauthBaseURLForRegion(region), "/")
	return oauthConfig{
		AuthorizeURL: base + "/api/v0/oauth/authorize",
		TokenURL:     base + "/api/v0/oauth/token",
		ClientID:     valueOrDefault(a.env["AGORA_OAUTH_CLIENT_ID"], defaultOAuthClientID),
		Scope:        valueOrDefault(a.env["AGORA_OAUTH_SCOPE"], defaultOAuthScope),
	}
}

// oauthBaseURLForRegion resolves the OAuth / SSO base URL for the requested
// region. Resolution order is:
//
//  1. an explicit process-env override (AGORA_OAUTH_BASE_URL),
//  2. the built-in region default (cn vs global).
//
// As with apiBaseURLForRegion, the explicit-env check uses the original
// process environment so only user-provided overrides bypass region defaults.
func (a *App) oauthBaseURLForRegion(region string) string {
	if override := strings.TrimSpace(a.explicitEnvValue("AGORA_OAUTH_BASE_URL")); override != "" {
		return override
	}
	if region == regionCN {
		return oauthBaseURLCN
	}
	return oauthBaseURL
}

// apiBaseURLForRegion resolves the control-plane API base URL for the
// requested region. Resolution order is:
//
//  1. an explicit process-env override (AGORA_API_BASE_URL),
//  2. the built-in region default (cn vs global).
//
// The explicit-env check intentionally uses explicitEnvValue so only
// user-provided overrides bypass region-aware host selection.
func (a *App) apiBaseURLForRegion(region string) string {
	if override := strings.TrimSpace(a.explicitEnvValue("AGORA_API_BASE_URL")); override != "" {
		return override
	}
	if region == regionCN {
		return apiBaseURLCN
	}
	return apiBaseURL
}

// explicitEnvValue returns the value the user explicitly supplied in the
// process environment before the CLI applied config-derived defaults.
// Prefer this over a.env when the code needs to distinguish:
//
//  1. a real user override such as `AGORA_API_BASE_URL=... agora ...`, from
//  2. a default value injected later by applyConfigToEnv().
//
// That distinction matters for region-aware endpoint selection.
func (a *App) explicitEnvValue(key string) string {
	if a.osEnv != nil {
		return a.osEnv[key]
	}
	if a.env != nil {
		return a.env[key]
	}
	return ""
}

func valueOrDefault(value, fallback string) string {
	if trimmed := strings.TrimSpace(value); trimmed != "" {
		return trimmed
	}
	return fallback
}

type pkcePair struct {
	CodeVerifier  string
	CodeChallenge string
}

func generatePKCE() (pkcePair, error) {
	raw, err := randomToken(64)
	if err != nil {
		return pkcePair{}, err
	}
	sum := sha256.Sum256([]byte(raw))
	return pkcePair{
		CodeVerifier:  raw,
		CodeChallenge: base64.RawURLEncoding.EncodeToString(sum[:]),
	}, nil
}

func randomToken(n int) (string, error) {
	buf := make([]byte, n)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(buf), nil
}

func openBrowser(target string) bool {
	name, args := browserOpenCommand(runtime.GOOS, target)
	return exec.Command(name, args...).Start() == nil
}

func browserOpenCommand(goos, target string) (string, []string) {
	switch goos {
	case "darwin":
		return "open", []string{target}
	case "windows":
		// Avoid `cmd /c start` because unescaped '&' in OAuth query strings can
		// be interpreted by cmd.exe, truncating the URL before PKCE parameters.
		return "rundll32", []string{"url.dll,FileProtocolHandler", target}
	default:
		return "xdg-open", []string{target}
	}
}

type callbackResult struct {
	Err      error
	PageData oauthSuccessPageData
}

type callbackServer struct {
	RedirectURI     string
	wait            chan callbackPayload
	errs            chan error
	results         chan callbackResult
	responseWritten chan error
	server          *http.Server
	listeners       []net.Listener
	deadline        time.Time
	callbackOnce    sync.Once
	completeOnce    sync.Once
}

type callbackPayload struct {
	Code  string
	State string
}

func waitForOAuthCallback(expectedState string, timeout time.Duration) (*callbackServer, error) {
	return waitForOAuthCallbackWithPage(expectedState, timeout, callbackPageConfig{})
}

func waitForOAuthCallbackWithPage(expectedState string, timeout time.Duration, page callbackPageConfig) (*callbackServer, error) {
	wait := make(chan callbackPayload, 1)
	errs := make(chan error, 1)
	results := make(chan callbackResult, 1)
	responseWritten := make(chan error, 1)
	mux := http.NewServeMux()
	srv := &http.Server{
		Handler: mux,
		// Set ReadHeaderTimeout to mitigate Slowloris attacks (gosec G112).
		// Even though this listens only on loopback interfaces, we still bound it.
		ReadHeaderTimeout: 10 * time.Second,
	}
	ln4, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		return nil, err
	}
	port := ln4.Addr().(*net.TCPAddr).Port
	listeners := []net.Listener{ln4}
	if ln6, err := net.Listen("tcp6", fmt.Sprintf("[::1]:%d", port)); err == nil {
		listeners = append(listeners, ln6)
	}
	cs := &callbackServer{
		RedirectURI:     fmt.Sprintf("http://localhost:%d/oauth/callback", port),
		wait:            wait,
		errs:            errs,
		results:         results,
		responseWritten: responseWritten,
		server:          srv,
		listeners:       listeners,
		deadline:        time.Now().Add(timeout),
	}
	mux.HandleFunc("/oauth/callback", func(w http.ResponseWriter, r *http.Request) {
		code := r.URL.Query().Get("code")
		state := r.URL.Query().Get("state")
		oauthErr := r.URL.Query().Get("error")
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'; img-src data:; font-src data:; script-src 'none'; base-uri 'none'; form-action 'none'; frame-ancestors 'none'")
		switch {
		case oauthErr != "":
			w.WriteHeader(http.StatusBadRequest)
			_, _ = io.WriteString(w, renderOAuthCallbackErrorPage(page, "Agora CLI login failed", "Return to the terminal for details."))
			cs.reportError(fmt.Errorf("OAuth authorization failed: %s", oauthErr))
		case code == "" || state == "":
			w.WriteHeader(http.StatusBadRequest)
			_, _ = io.WriteString(w, renderOAuthCallbackErrorPage(page, "Missing callback fields", "The OAuth callback did not include the required code and state fields."))
			cs.reportError(errors.New("OAuth callback did not include the required code and state fields."))
		case state != expectedState:
			w.WriteHeader(http.StatusBadRequest)
			_, _ = io.WriteString(w, renderOAuthCallbackErrorPage(page, "Login state mismatch", "Return to the terminal and restart login to protect this session."))
			cs.reportError(errors.New("OAuth state mismatch."))
		default:
			accepted := false
			cs.callbackOnce.Do(func() {
				accepted = true
				wait <- callbackPayload{Code: code, State: state}
			})
			if !accepted {
				w.WriteHeader(http.StatusConflict)
				_, _ = io.WriteString(w, renderOAuthCallbackErrorPage(page, "Login callback already received", "Return to the terminal for details."))
				return
			}

			remaining := time.Until(cs.deadline)
			if remaining <= 0 {
				w.WriteHeader(http.StatusGatewayTimeout)
				_, _ = io.WriteString(w, renderOAuthCallbackErrorPage(page, "Login timed out", "Return to the terminal and restart login."))
				cs.responseWritten <- errors.New("OAuth callback timed out before authentication completed.")
				return
			}
			select {
			case result := <-results:
				var writeErr error
				if result.Err != nil {
					w.WriteHeader(http.StatusInternalServerError)
					_, writeErr = io.WriteString(w, renderOAuthCallbackErrorPage(page, "Agora CLI login failed", "Return to the terminal for details."))
				} else {
					w.WriteHeader(http.StatusOK)
					_, writeErr = io.WriteString(w, renderOAuthCallbackSuccessPage(page, result.PageData))
				}
				cs.responseWritten <- writeErr
			case <-time.After(remaining):
				w.WriteHeader(http.StatusGatewayTimeout)
				_, _ = io.WriteString(w, renderOAuthCallbackErrorPage(page, "Login timed out", "Return to the terminal and restart login."))
				cs.responseWritten <- errors.New("OAuth callback timed out before authentication completed.")
			}
		}
	})
	for _, listener := range listeners {
		go func(ln net.Listener) {
			_ = srv.Serve(ln)
		}(listener)
	}
	go func() {
		<-time.After(timeout)
		cs.reportError(errors.New("Timed out waiting for the OAuth callback. Re-run with --no-browser to copy the URL manually, or check that your browser completed the login flow."))
	}()
	return cs, nil
}

func (c *callbackServer) Wait() (callbackPayload, error) {
	select {
	case payload := <-c.wait:
		return payload, nil
	case err := <-c.errs:
		return callbackPayload{}, err
	}
}

func (c *callbackServer) reportError(err error) {
	select {
	case c.errs <- err:
	default:
	}
}

// Complete releases the pending browser request only after the login flow has
// exchanged the authorization code, stored the session, and reset runtime state.
func (c *callbackServer) Complete(err error) error {
	return c.complete(callbackResult{Err: err})
}

// CompleteSuccess releases the browser only after the session has been stored,
// and supplies the non-sensitive runtime values rendered into the success page.
func (c *callbackServer) CompleteSuccess(data oauthSuccessPageData) error {
	return c.complete(callbackResult{PageData: data})
}

func (c *callbackServer) complete(result callbackResult) error {
	completed := false
	c.completeOnce.Do(func() {
		completed = true
		c.results <- result
	})
	if !completed {
		return errors.New("OAuth callback was already completed.")
	}

	select {
	case writeErr := <-c.responseWritten:
		return writeErr
	default:
	}
	remaining := time.Until(c.deadline)
	if remaining <= 0 {
		return errors.New("Timed out writing the OAuth callback response.")
	}
	select {
	case writeErr := <-c.responseWritten:
		return writeErr
	case <-time.After(remaining):
		return errors.New("Timed out writing the OAuth callback response.")
	}
}

func (c *callbackServer) Close() error {
	// net/http finishes the browser response after the callback handler returns.
	// Give active handlers time to drain, even if the OAuth deadline has passed.
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	firstErr := c.server.Shutdown(ctx)
	if firstErr != nil {
		_ = c.server.Close()
	}
	for _, listener := range c.listeners {
		if err := listener.Close(); err != nil && !errors.Is(err, net.ErrClosed) && firstErr == nil {
			firstErr = err
		}
	}
	return firstErr
}

type tokenResponse struct {
	AccessToken  string      `json:"access_token"`
	ExpiresIn    int         `json:"expires_in"`
	RefreshToken string      `json:"refresh_token"`
	Scope        interface{} `json:"scope"`
	TokenType    string      `json:"token_type"`
}

func normalizeScope(v interface{}) string {
	switch x := v.(type) {
	case string:
		return x
	case []interface{}:
		out := make([]string, 0, len(x))
		for _, item := range x {
			if s, ok := item.(string); ok {
				out = append(out, s)
			}
		}
		return strings.Join(out, ",")
	default:
		return ""
	}
}

func (a *App) exchangeAuthorizationCode(tokenURL, clientID, code, codeVerifier, redirectURI string) (session, error) {
	values := url.Values{
		"client_id":     []string{clientID},
		"code":          []string{code},
		"code_verifier": []string{codeVerifier},
		"grant_type":    []string{"authorization_code"},
		"redirect_uri":  []string{redirectURI},
	}
	return a.exchangeToken(tokenURL, values)
}

func (a *App) refreshAccessToken(refreshToken string) (session, error) {
	cfg := a.oauthConfigForRegion(a.authRegionFromContext())
	values := url.Values{
		"client_id":     []string{cfg.ClientID},
		"grant_type":    []string{"refresh_token"},
		"refresh_token": []string{refreshToken},
	}
	return a.exchangeToken(cfg.TokenURL, values)
}

func (a *App) exchangeToken(tokenURL string, values url.Values) (session, error) {
	req, err := http.NewRequest(http.MethodPost, tokenURL, strings.NewReader(values.Encode()))
	if err != nil {
		return session{}, err
	}
	req.Header.Set("content-type", "application/x-www-form-urlencoded")
	resp, err := a.httpClient.Do(req)
	if err != nil {
		return session{}, err
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		detail := strings.TrimSpace(string(body))
		if detail == "" {
			detail = http.StatusText(resp.StatusCode)
		}
		return session{}, &cliError{
			Message:    fmt.Sprintf("OAuth token exchange failed (HTTP %d): %s", resp.StatusCode, detail),
			Code:       "AUTH_OAUTH_EXCHANGE_FAILED",
			HTTPStatus: resp.StatusCode,
			RequestID:  responseRequestID(resp.Header),
		}
	}
	var token tokenResponse
	if err := json.Unmarshal(body, &token); err != nil {
		return session{}, err
	}
	if token.AccessToken == "" || token.RefreshToken == "" || token.TokenType == "" || token.ExpiresIn <= 0 || normalizeScope(token.Scope) == "" {
		var raw map[string]any
		_ = json.Unmarshal(body, &raw)
		_ = appendAppLog("debug", "oauth.token.response.invalid_shape", a.env, map[string]any{
			"response":     raw,
			"responseKeys": sortedMapKeys(raw),
		})
		return session{}, &cliError{Message: "OAuth token response was missing required fields.", Code: "AUTH_OAUTH_RESPONSE_INVALID"}
	}
	now := time.Now().UTC()
	return session{
		AccessToken:  token.AccessToken,
		RefreshToken: token.RefreshToken,
		TokenType:    token.TokenType,
		Scope:        normalizeScope(token.Scope),
		ObtainedAt:   now.Format(time.RFC3339),
		ExpiresAt:    now.Add(time.Duration(token.ExpiresIn) * time.Second).Format(time.RFC3339),
	}, nil
}

func isAuthRequired(err error) bool {
	if err == nil {
		return false
	}
	var structured *cliError
	if errors.As(err, &structured) && (structured.Code == "AUTH_UNAUTHENTICATED" || structured.Code == "AUTH_SESSION_EXPIRED") {
		return true
	}
	msg := err.Error()
	return strings.Contains(msg, "Run `agora login` first") || strings.Contains(msg, "No refresh token available")
}

const noLocalSessionErrorMessage = "No local Agora session found. Run `agora login` first."

func noLocalSessionError() error {
	return &cliError{Message: noLocalSessionErrorMessage, Code: "AUTH_UNAUTHENTICATED"}
}

// hasPersistedNonEmptySession reports whether session.json exists, parses,
// and contains a non-empty access token. Shell completion consults this
// before serving the on-disk project list cache so we never show
// API-derived project names when the user has no local session (logout
// already clears the cache; this also covers stray cache files without a
// matching session).
func hasPersistedNonEmptySession(env map[string]string) bool {
	s, err := loadSession(env)
	if err != nil || s == nil {
		return false
	}
	if strings.TrimSpace(s.AccessToken) == "" {
		return false
	}
	if strings.TrimSpace(s.ExpiresAt) == "" {
		return true
	}
	expiresAt, err := time.Parse(time.RFC3339Nano, strings.TrimSpace(s.ExpiresAt))
	if err != nil {
		return false
	}
	return time.Now().Before(expiresAt)
}

func currentOutputModeFromArgs(env map[string]string) outputMode {
	mode := resolveConfiguredOutputMode("", env)
	if output := readRawFlagValue(os.Args[1:], "--output"); output == "json" || output == "pretty" {
		mode = outputMode(output)
	}
	if hasFlag(os.Args[1:], "--json") {
		mode = outputJSON
	}
	return mode
}

// shouldPromptForLogin reports whether `promptForLogin` may engage the user
// interactively (or auto-confirm via --yes / AGORA_NO_INPUT). Industry
// convention for `-y` / `--yes` flags is "assume yes to confirmation
// prompts" — NOT "spawn brand-new interactive flows in non-interactive
// contexts". So JSON, CI, and non-TTY runs always fail fast with the
// existing AUTH_UNAUTHENTICATED error, regardless of --yes.
func (a *App) shouldPromptForLogin() bool {
	return decideShouldPromptForLogin(currentOutputModeFromArgs(a.env), isCIEnvironment(a.osEnv), isTTY(os.Stdin))
}

// decideShouldPromptForLogin is the pure-function form of
// shouldPromptForLogin so tests can drive every code path without having
// to forge os.Args, os.Stdin, or the CI env. The fix here is that
// `--yes` / AGORA_NO_INPUT no longer short-circuits the JSON/CI/non-TTY
// guards: those contexts always fail with AUTH_UNAUTHENTICATED so we
// never silently launch an OAuth browser flow in CI.
func decideShouldPromptForLogin(mode outputMode, ci bool, stdinIsTTY bool) bool {
	if mode == outputJSON {
		return false
	}
	if ci {
		return false
	}
	return stdinIsTTY
}

func readConfirmYesDefault(in io.Reader, out io.Writer, prompt string) (bool, error) {
	reader := bufio.NewReader(in)
	for {
		if _, err := fmt.Fprint(out, prompt); err != nil {
			return false, err
		}
		answer, err := reader.ReadString('\n')
		if err != nil && !errors.Is(err, io.EOF) {
			return false, err
		}
		normalized := strings.ToLower(strings.TrimSpace(answer))
		switch normalized {
		case "", "y", "yes":
			return true, nil
		case "n", "no":
			return false, nil
		}
		if _, writeErr := fmt.Fprintln(out, "Please answer y or n."); writeErr != nil {
			return false, writeErr
		}
		if errors.Is(err, io.EOF) {
			return false, io.EOF
		}
	}
}

func (a *App) loginPromptRegion() string { return a.authRegionFromContext() }

func (a *App) promptForLogin() error {
	if !a.shouldPromptForLogin() {
		return noLocalSessionError()
	}
	// Interactive context: either auto-confirm via --yes / AGORA_NO_INPUT
	// (the "yes to the confirmation prompt" semantic) or ask the user.
	if a.noInput() {
		if _, err := fmt.Fprintln(os.Stderr, "This command requires an Agora account. Continuing without prompting because --yes is set."); err != nil {
			return err
		}
		_, err := a.login(false, a.loginPromptRegion(), "", nil)
		return err
	}
	if _, err := fmt.Fprintln(os.Stderr, "This command requires an Agora account."); err != nil {
		return err
	}
	confirm, err := readConfirmYesDefault(os.Stdin, os.Stderr, "Sign in now? [Y/n]: ")
	if err != nil {
		return err
	}
	if !confirm {
		return noLocalSessionError()
	}
	// Interactive auth prompt path is pretty-only by construction
	// (shouldPromptForLogin gates JSON/CI), so no progress emitter is needed.
	_, err = a.login(false, a.loginPromptRegion(), "", nil)
	return err
}

func (a *App) ensureValidAccessToken() (*session, error) {
	s, err := loadSession(a.env)
	if err != nil {
		return nil, err
	}
	if s == nil {
		if err := a.promptForLogin(); err != nil {
			return nil, err
		}
		s, err = loadSession(a.env)
		if err != nil {
			return nil, err
		}
		if s == nil {
			return nil, noLocalSessionError()
		}
	}
	expiry, err := time.Parse(time.RFC3339, s.ExpiresAt)
	if err != nil {
		return nil, err
	}
	if expiry.After(time.Now().Add(1 * time.Minute)) {
		return s, nil
	}
	refreshed, err := a.refreshAccessToken(s.RefreshToken)
	if err != nil {
		return nil, err
	}
	if err := saveSession(a.env, refreshed); err != nil {
		return nil, err
	}
	return &refreshed, nil
}

func (a *App) apiRequest(method, pathname string, query map[string]string, body any, out any) error {
	s, err := a.ensureValidAccessToken()
	if err != nil {
		return err
	}
	makeReq := func(token *session) (*http.Request, error) {
		base := strings.TrimRight(a.apiBaseURLForRegion(a.authRegionFromContext()), "/")
		u, err := url.Parse(base + pathname)
		if err != nil {
			return nil, err
		}
		q := u.Query()
		for k, v := range query {
			if v != "" {
				q.Set(k, v)
			}
		}
		u.RawQuery = q.Encode()
		var reader io.Reader
		if body != nil {
			raw, err := json.Marshal(body)
			if err != nil {
				return nil, err
			}
			reader = bytes.NewReader(raw)
		}
		req, err := http.NewRequest(method, u.String(), reader)
		if err != nil {
			return nil, err
		}
		req.Header.Set("Authorization", token.TokenType+" "+token.AccessToken)
		req.Header.Set("User-Agent", agoraUserAgent(a.osEnv))
		if body != nil {
			req.Header.Set("content-type", "application/json")
		}
		return req, nil
	}
	for attempt := 0; attempt < 2; attempt++ {
		req, err := makeReq(s)
		if err != nil {
			return err
		}
		resp, err := a.httpClient.Do(req)
		if err != nil {
			return err
		}
		raw, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		if resp.StatusCode == http.StatusUnauthorized && attempt == 0 {
			refreshed, err := a.refreshAccessToken(s.RefreshToken)
			if err != nil {
				return err
			}
			if err := saveSession(a.env, refreshed); err != nil {
				return err
			}
			s = &refreshed
			continue
		}
		if resp.StatusCode < 200 || resp.StatusCode >= 300 {
			if resp.StatusCode == http.StatusUnauthorized {
				return &cliError{
					Message:    "session expired or invalid. Run `agora login` to re-authenticate.",
					Code:       "AUTH_SESSION_EXPIRED",
					HTTPStatus: resp.StatusCode,
					RequestID:  responseRequestID(resp.Header),
				}
			}
			return apiResponseError(resp.StatusCode, raw, resp.Header)
		}
		return json.Unmarshal(raw, out)
	}
	return fmt.Errorf("%s %s failed after retry", method, pathname)
}

func agoraUserAgent(env map[string]string) string {
	base := "agora-cli/" + version
	if agent := agentLabelFromOSEnv(env); agent != "" {
		return base + " agent/" + sanitizeUserAgentToken(agent)
	}
	return base
}

func sanitizeUserAgentToken(value string) string {
	value = strings.ReplaceAll(value, "\n", " ")
	value = strings.ReplaceAll(value, "\r", " ")
	return strings.TrimSpace(value)
}

func apiResponseError(statusCode int, raw []byte, header http.Header) error {
	detail := strings.TrimSpace(string(raw))
	code := ""
	var parsed map[string]any
	if err := json.Unmarshal(raw, &parsed); err == nil {
		code = firstString(parsed, "code", "errorCode", "error_code")
		if message := firstString(parsed, "message", "error", "error_description"); message != "" {
			detail = message
		}
	}
	if detail == "" {
		detail = http.StatusText(statusCode)
	}
	return &cliError{
		Message:    fmt.Sprintf("API error (HTTP %d): %s", statusCode, detail),
		Code:       code,
		HTTPStatus: statusCode,
		RequestID:  responseRequestID(header),
	}
}

func firstString(values map[string]any, keys ...string) string {
	for _, key := range keys {
		if value, ok := values[key].(string); ok && strings.TrimSpace(value) != "" {
			return strings.TrimSpace(value)
		}
	}
	return ""
}

func responseRequestID(header http.Header) string {
	for _, key := range []string{"X-Request-ID", "X-Agora-Request-ID", "X-Trace-ID"} {
		if value := strings.TrimSpace(header.Get(key)); value != "" {
			return value
		}
	}
	return ""
}

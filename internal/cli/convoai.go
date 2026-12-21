package cli

import (
	"bytes"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"strconv"
	"strings"

	"github.com/spf13/cobra"
)

const convoAIMaxBody = 10 * 1024 * 1024

type convoAIOptions struct {
	AppID, Project, Endpoint, File string
	DryRun                         bool
}

func (a *App) buildConvoAICommand() *cobra.Command {
	options := &convoAIOptions{}
	root := &cobra.Command{Use: "convoai", Short: "Configure and manage Conversational AI V3 agents and sessions",
		Long: "Manage saved agents and active sessions using the V3 Platform API. Agent IDs identify saved configurations; agent_session_id identifies a running session. Use --file for JSON request bodies and --dry-run to validate without network access. REST credentials are separate from Console login."}
	root.PersistentFlags().StringVar(&options.AppID, "app-id", "", "Agora App ID; alternatively AGORA_APP_ID or --project")
	root.PersistentFlags().StringVar(&options.Project, "project", "", "resolve a Console project name or ID using the existing project context")
	root.PersistentFlags().StringVar(&options.Endpoint, "endpoint", "", "GA-compatible API origin only; Preview is unsupported. Default: https://agents.api.agora.io")
	contract, err := convoAIContractOnce()
	if err != nil {
		root.RunE = func(*cobra.Command, []string) error { return err }
		return root
	}
	groups := map[string]*cobra.Command{}
	for _, op := range contract.Operations {
		group := groups[op.Group]
		if group == nil {
			group = &cobra.Command{Use: op.Group, Short: "Manage Conversational AI " + op.Group + " resources"}
			groups[op.Group] = group
			root.AddCommand(group)
		}
		group.AddCommand(a.buildConvoAIOperation(op, options))
	}
	root.AddCommand(&cobra.Command{Use: "schema", Short: "Print the pinned V3 OpenAPI contract (offline)", Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, _ []string) error {
		var schema any
		if err := json.Unmarshal(convoAISpec, &schema); err != nil {
			return err
		}
		return renderResult(cmd, "convoai schema", schema)
	}})
	root.AddCommand(a.buildConvoAIMigrateCommand())
	return root
}

func (a *App) buildConvoAIOperation(op convoAIOperation, shared *convoAIOptions) *cobra.Command {
	var file string
	var dryRun bool
	params := map[string]*string{}
	var positional []convoAIParameter
	use := op.Verb
	for _, p := range op.Parameters {
		if p.In == "path" && p.Name != "appid" {
			positional = append(positional, p)
			use += " <" + p.Name + ">"
		}
	}
	cmd := &cobra.Command{Use: use, Short: op.Summary, Args: cobra.ExactArgs(len(positional)), RunE: func(cmd *cobra.Command, args []string) error {
		options := *shared
		options.File = file
		options.DryRun = dryRun
		values := map[string]string{}
		for i, p := range positional {
			values[p.Name] = args[i]
		}
		for name, value := range params {
			if cmd.Flags().Changed(convoAIFlag(name)) {
				values[name] = *value
			}
		}
		result, err := a.runConvoAIOperation(cmd, op, options, values)
		if err != nil {
			return err
		}
		return renderResult(cmd, "convoai "+op.Group+" "+op.Verb, result)
	}}
	if cmd.Short == "" {
		cmd.Short = op.ID
	}
	cmd.Long = cmd.Short + ". Uses " + op.Method + " " + op.Path + ".\n\nRequests are never retried automatically. List commands return one page; pass next_cursor through --cursor. Saved-resource updates require the latest ETag where --if-match is required. Session actions acknowledge acceptance, not completion; retrieve the session to inspect its state."
	if op.RequestBody != nil {
		cmd.Flags().StringVar(&file, "file", "", "JSON request file, or - for stdin; contents are never echoed")
	}
	cmd.Flags().BoolVar(&dryRun, "dry-run", false, "validate locally without credentials, network requests or resource changes")
	for _, p := range op.Parameters {
		if p.In != "query" && p.In != "header" {
			continue
		}
		value := new(string)
		params[p.Name] = value
		usage := p.Description
		if p.Required {
			usage = "Required. " + usage
		}
		cmd.Flags().StringVar(value, convoAIFlag(p.Name), "", usage)
	}
	return cmd
}

func convoAIFlag(name string) string { return strings.ReplaceAll(strings.ToLower(name), "_", "-") }

func readConvoAIJSON(cmd *cobra.Command, path string) (any, error) {
	if path == "" {
		return nil, convoAIInvalid("Pass --file <request.json> or --file - for stdin. Use --dry-run to validate before deployment.")
	}
	reader := cmd.InOrStdin()
	if path != "-" {
		file, err := os.Open(path)
		if err != nil {
			return nil, convoAIInvalid("Cannot read the request file; check its path and permissions.")
		}
		defer file.Close()
		reader = file
	}
	data, err := io.ReadAll(io.LimitReader(reader, convoAIMaxBody+1))
	if err != nil || len(data) > convoAIMaxBody {
		return nil, convoAIInvalid("Request file must be readable and no larger than 10 MiB.")
	}
	var body any
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber()
	if err := decoder.Decode(&body); err != nil {
		return nil, convoAIInvalid("Request file must contain one valid JSON object. Parser details are omitted to protect secrets.")
	}
	if _, ok := body.(map[string]any); !ok {
		return nil, convoAIInvalid("Request body must be a JSON object.")
	}
	var extra any
	if decoder.Decode(&extra) != io.EOF {
		return nil, convoAIInvalid("Request file must contain exactly one JSON object.")
	}
	return body, nil
}

var convoAIAppIDPattern = regexp.MustCompile(`^[a-fA-F0-9]{32}$`)
var convoAISessionIDPattern = regexp.MustCompile(`^[a-z0-9]{32}$`)

func (a *App) runConvoAIOperation(cmd *cobra.Command, op convoAIOperation, options convoAIOptions, values map[string]string) (any, error) {
	if err := a.requireV3Engine(options); err != nil {
		return nil, err
	}
	var body any
	if op.RequestBody != nil && (op.RequestBody.Required || options.File != "") {
		var err error
		body, err = readConvoAIJSON(cmd, options.File)
		if err != nil {
			return nil, err
		}
		if err = convoAIValidateBody(op, body); err != nil {
			return nil, err
		}
	}
	query := url.Values{}
	headers := http.Header{}
	path := op.Path
	for _, p := range op.Parameters {
		if p.Name == "appid" {
			continue
		}
		value, present := values[p.Name]
		if p.Required && (!present || strings.TrimSpace(value) == "") {
			return nil, convoAIInvalid("Missing " + p.Name + ". For conditional writes, retrieve the resource and pass its ETag through --if-match.")
		}
		if !present {
			continue
		}
		var typed any = value
		switch p.Schema["type"] {
		case "integer":
			n, err := strconv.ParseInt(value, 10, 64)
			if err != nil {
				return nil, convoAIInvalid("--" + convoAIFlag(p.Name) + " must be an integer.")
			}
			typed = n
		case "array":
			// The pinned query arrays use form serialization with explode=false.
			items := strings.Split(value, ",")
			array := make([]any, len(items))
			for i, item := range items {
				array[i] = item
			}
			typed = array
		}
		// The source's Idempotency-Key regex is double-escaped. Enforce its
		// documented printable ASCII contract explicitly instead (see SOURCE.md).
		if p.Name == "Idempotency-Key" {
			if len(value) == 0 || len(value) > 256 || strings.IndexFunc(value, func(r rune) bool { return r < 0x21 || r > 0x7e }) >= 0 {
				return nil, convoAIInvalid("Idempotency-Key must contain 1–256 printable ASCII characters without spaces.")
			}
		} else if err := convoAIValidateSchema(p.Schema, typed); err != nil {
			return nil, err
		}
		if strings.ContainsAny(value, "\r\n") {
			return nil, convoAIInvalid("Parameters must not contain line breaks.")
		}
		switch p.In {
		case "path":
			if value == "." || value == ".." || strings.ContainsAny(value, "/?#\\") {
				return nil, convoAIInvalid("Resource identifiers must be a single path segment.")
			}
			if p.Name == "agent_session_id" && !convoAISessionIDPattern.MatchString(value) {
				return nil, convoAIInvalid("Use the 32-character agent_session_id returned by session start, not the saved agent UUID.")
			}
			path = strings.ReplaceAll(path, "{"+p.Name+"}", url.PathEscape(value))
		case "query":
			query.Set(p.Name, value)
		case "header":
			headers.Set(p.Name, value)
		}
	}
	if headers.Get("If-Match") != "" && headers.Get("If-None-Match") != "" {
		return nil, convoAIInvalid("Choose --if-match or --if-none-match, not both.")
	}
	if options.AppID != "" && options.Project != "" {
		return nil, convoAIInvalid("Choose --app-id or --project, not both.")
	}
	appID := options.AppID
	if appID == "" && options.Project == "" {
		appID = a.env["AGORA_APP_ID"]
	}
	if appID != "" && !convoAIAppIDPattern.MatchString(appID) {
		return nil, convoAIInvalid("App ID must be 32 hexadecimal characters; a Console project ID is not an App ID.")
	}
	endpoint, err := convoAIEndpoint(options.Endpoint, a.env)
	if err != nil {
		return nil, err
	}
	if options.DryRun {
		return map[string]any{"valid": true, "dryRun": true, "operation": op.ID, "method": op.Method, "path": op.Path, "endpoint": endpoint, "validation": "local; server authorization, provider availability and saved-state checks are not performed"}, nil
	}
	auth, err := convoAIAuthorization(a.env)
	if err != nil {
		return nil, err
	}
	if appID == "" {
		target, err := a.resolveProjectTarget(options.Project)
		if err != nil {
			return nil, err
		}
		if target.region == regionCN {
			return nil, engineCNError()
		}
		appID = target.project.AppID
		if !convoAIAppIDPattern.MatchString(appID) {
			return nil, convoAIInvalid("Resolved project has an invalid App ID.")
		}
	}
	path = strings.ReplaceAll(path, "{appid}", appID)
	requestURL := endpoint + path
	if len(query) > 0 {
		requestURL += "?" + query.Encode()
	}
	var encoded []byte
	if body != nil {
		encoded, err = json.Marshal(body)
		if err != nil {
			return nil, err
		}
		headers.Set("Content-Type", "application/json")
	}
	req, err := http.NewRequestWithContext(cmd.Context(), op.Method, requestURL, bytes.NewReader(encoded))
	if err != nil {
		return nil, convoAIInvalid("Cannot construct the Platform request.")
	}
	req.Header = headers
	req.Header.Set("Authorization", auth)
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "agora-cli/"+formattedVersion())
	client := *a.httpClient
	client.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	response, err := client.Do(req)
	if err != nil {
		return nil, &cliError{Code: "CONVOAI_CONNECTION_FAILED", Message: "Platform request failed or timed out. Check connectivity and the endpoint. A mutation may already have succeeded; inspect resources before retrying, and reuse the session idempotency key."}
	}
	defer response.Body.Close()
	requestID := convoAISafeRequestID(response.Header.Get("Agora-Request-Id"))
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		if op.Verb == "history" && (response.StatusCode == 403 || response.StatusCode == 409) {
			message := "History access denied. Check project permissions and the session data policy; retention none disables history reads."
			if response.StatusCode == 409 {
				message = "Live history requires a running session. Use session get with the same agent_session_id to check its state."
			}
			return nil, &cliError{Code: "CONVOAI_API_ERROR", HTTPStatus: response.StatusCode, RequestID: requestID, Message: message}
		}
		return nil, convoAIHTTPError(response.StatusCode, requestID)
	}
	data, err := io.ReadAll(io.LimitReader(response.Body, convoAIMaxBody+1))
	if err != nil || len(data) > convoAIMaxBody {
		return nil, convoAIResponseError(response.StatusCode, requestID)
	}
	var result any
	if err = json.Unmarshal(data, &result); err != nil {
		return nil, convoAIResponseError(response.StatusCode, requestID)
	}
	responseSchema, ok := op.Responses[strconv.Itoa(response.StatusCode)]
	if !ok {
		return nil, convoAIResponseError(response.StatusCode, requestID)
	}
	if schema, ok := responseSchema.Content["application/json"]; ok {
		if err = convoAIValidateSchema(schema.Schema, result); err != nil {
			return nil, convoAIResponseError(response.StatusCode, requestID)
		}
	}
	secrets := []string{a.env["AGORA_CUSTOMER_ID"], a.env["AGORA_CUSTOMER_SECRET"], a.env["AGORA_CONVOAI_TOKEN"]}
	secrets = append(secrets, convoAIRequestSecrets(body)...)
	return convoAIScrubKnownSecrets(map[string]any{"body": convoAIRedact(result), "httpStatus": response.StatusCode, "requestId": requestID, "etag": response.Header.Get("ETag")}, secrets), nil
}

func convoAIEndpoint(explicit string, env map[string]string) (string, error) {
	endpoint := strings.TrimSpace(explicit)
	if endpoint == "" {
		endpoint = strings.TrimSpace(env["AGORA_AGENTS_V3_BASE_URL"])
	}
	if endpoint == "" {
		endpoint = "https://agents.api.agora.io"
	}
	u, err := url.Parse(endpoint)
	if err != nil || u.Host == "" || u.User != nil || (u.Path != "" && u.Path != "/") || u.RawQuery != "" || u.ForceQuery || u.Fragment != "" || strings.Contains(endpoint, "#") {
		return "", convoAIInvalid("Endpoint must be an HTTPS origin without credentials, path, query or fragment.")
	}
	if strings.EqualFold(strings.TrimSuffix(u.Hostname(), "."), "preview.ai.agora.io") {
		return "", convoAIInvalid("Preview is incompatible with the pinned GA API contract. Use a verified GA-compatible origin; adding /conversational-ai does not resolve the response and action-route differences.")
	}
	ip := net.ParseIP(u.Hostname())
	if u.Scheme != "https" && !(u.Scheme == "http" && ip != nil && ip.IsLoopback()) {
		return "", convoAIInvalid("Endpoint requires HTTPS; HTTP is allowed only for loopback tests.")
	}
	return strings.TrimRight(endpoint, "/"), nil
}

func convoAIAuthorization(env map[string]string) (string, error) {
	token, id, secret := env["AGORA_CONVOAI_TOKEN"], env["AGORA_CUSTOMER_ID"], env["AGORA_CUSTOMER_SECRET"]
	if token != "" && (id != "" || secret != "") {
		return "", convoAIInvalid("Choose ConvoAI token authentication or the customer ID/secret pair, not both.")
	}
	if token != "" {
		if strings.IndexFunc(token, func(r rune) bool { return r <= 32 || r >= 127 }) >= 0 {
			return "", convoAIInvalid("AGORA_CONVOAI_TOKEN must not contain whitespace or non-ASCII characters.")
		}
		return "agora token=" + token, nil
	}
	if id != "" && secret != "" {
		if strings.Contains(id, ":") || strings.ContainsAny(id+secret, "\r\n") {
			return "", convoAIInvalid("REST credentials contain unsupported characters.")
		}
		req := &http.Request{Header: http.Header{}}
		req.SetBasicAuth(id, secret)
		return req.Header.Get("Authorization"), nil
	}
	return "", &cliError{Code: "AUTH_UNAUTHENTICATED", Message: "Set AGORA_CONVOAI_TOKEN (with the ConvoAI service grant), or both AGORA_CUSTOMER_ID and AGORA_CUSTOMER_SECRET. Console login and client RTC tokens do not authenticate Platform requests."}
}

func convoAISafeRequestID(value string) string {
	if len(value) > 128 || strings.IndexFunc(value, func(r rune) bool {
		return !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || strings.ContainsRune("-_.:", r))
	}) >= 0 {
		return ""
	}
	return value
}
func convoAIResponseError(status int, id string) error {
	return &cliError{Code: "CONVOAI_INVALID_RESPONSE", HTTPStatus: status, RequestID: id, Message: "Platform returned a response that does not match the pinned API contract. The request may have succeeded; inspect the resource before retrying and report the request ID. For session starts, use session list/get to reconcile the outcome; if retrying, reuse the original idempotency key and identical request, never a new key. Preview is unsupported. Response contents are omitted to protect secrets."}
}
func convoAIHTTPError(status int, id string) error {
	code, message := "CONVOAI_API_ERROR", "Platform rejected the request. Check the pinned API schema and contact support with the request ID."
	switch status {
	case 401:
		code = "AUTH_UNAUTHENTICATED"
		message = "Platform authentication failed. Renew the ConvoAI token or verify the customer ID/secret pair."
	case 403:
		message = "Platform access denied. Verify project permissions, authentication method and provider access."
	case 404:
		message = "Resource not found. Check the App ID, endpoint and resource identifier; saved agent IDs and session IDs are different."
	case 409:
		message = "Platform reported a conflict. Inspect the resource or list sessions before retrying. Reuse the same session idempotency key; do not start a duplicate session."
	case 412:
		message = "Resource changed since it was read. Retrieve it again, review your changes and retry with the new ETag."
	case 429:
		message = "Platform rate limit reached. Wait before retrying; inspect mutation results before resubmitting."
	}
	return &cliError{Code: code, Message: message, HTTPStatus: status, RequestID: id}
}

// Do not emit arbitrary server error bodies. Successful responses also undergo
// defense-in-depth redaction, including provider credential maps and URLs.
func convoAIRedact(value any) any {
	switch v := value.(type) {
	case map[string]any:
		out := map[string]any{}
		for k, item := range v {
			lower := strings.ToLower(k)
			if strings.Contains(lower, "token") || strings.Contains(lower, "password") || strings.Contains(lower, "credential") || strings.Contains(lower, "secret") || lower == "headers" || lower == "authorization" || lower == "api_key" || lower == "encryption" || lower == "url" || lower == "value" || lower == "fields" || lower == "auth" {
				out[k] = "[redacted]"
			} else {
				out[k] = convoAIRedact(item)
			}
		}
		return out
	case []any:
		out := make([]any, len(v))
		for i, item := range v {
			out[i] = convoAIRedact(item)
		}
		return out
	default:
		return v
	}
}

// A nonconforming service can echo a credential in an otherwise innocuous
// response field. Remove known request/environment credentials as well.
func convoAIRequestSecrets(value any) []string {
	var result []string
	var collect func(any)
	collect = func(v any) {
		switch x := v.(type) {
		case string:
			if x != "" && !strings.HasPrefix(x, "$secrets.") {
				result = append(result, x)
			}
		case map[string]any:
			for _, child := range x {
				collect(child)
			}
		case []any:
			for _, child := range x {
				collect(child)
			}
		}
	}
	var walk func(any)
	walk = func(v any) {
		switch x := v.(type) {
		case map[string]any:
			for key, child := range x {
				lower := strings.ToLower(key)
				if strings.Contains(lower, "credential") || strings.Contains(lower, "secret") || strings.Contains(lower, "token") || strings.Contains(lower, "password") || lower == "headers" || lower == "encryption" || lower == "value" {
					collect(child)
				} else {
					walk(child)
				}
			}
		case []any:
			for _, child := range x {
				walk(child)
			}
		}
	}
	walk(value)
	return result
}
func convoAIScrubKnownSecrets(value any, secrets []string) any {
	switch v := value.(type) {
	case string:
		for _, secret := range secrets {
			if secret != "" {
				v = strings.ReplaceAll(v, secret, "[redacted]")
			}
		}
		return v
	case map[string]any:
		for key, child := range v {
			v[key] = convoAIScrubKnownSecrets(child, secrets)
		}
		return v
	case []any:
		for i, child := range v {
			v[i] = convoAIScrubKnownSecrets(child, secrets)
		}
		return v
	default:
		return value
	}
}

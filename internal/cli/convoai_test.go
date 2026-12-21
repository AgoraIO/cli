package cli

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const testPlatformAppID = "0123456789abcdef0123456789abcdef"
const testPlatformAgentID = "12345678-1234-4234-8234-123456789abc"
const testPlatformSessionID = "abcdefghijklmnopqrstuv0123456789"

func platformRequestFile(t *testing.T, body string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "request.json")
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestConvoAIStdinAndSensitiveOutput(t *testing.T) {
	a := &App{env: map[string]string{}, httpClient: http.DefaultClient}
	cmd := a.buildRoot()
	var out bytes.Buffer
	cmd.SetOut(&out)
	cmd.SetErr(&out)
	cmd.SetIn(strings.NewReader(`{"agent_name":"Support"}`))
	cmd.SetArgs([]string{"convoai", "agent", "create", "--file", "-", "--dry-run", "--json"})
	if err := cmd.Execute(); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), `"valid":true`) {
		t.Fatal(out.String())
	}
	input := map[string]any{"credential": map[string]any{"fields": map[string]any{"api_key": "private-provider-key"}}}
	response := convoAIScrubKnownSecrets(convoAIRedact(map[string]any{"description": "echo private-provider-key", "value": "private-provider-key", "agent_id": testPlatformAgentID}), convoAIRequestSecrets(input))
	data, err := json.Marshal(response)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(data), "private-provider-key") || !strings.Contains(string(data), testPlatformAgentID) {
		t.Fatal(string(data))
	}
}

func TestConvoAIConditionalWritePaginationAndActions(t *testing.T) {
	var requests []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests = append(requests, r.Method+" "+r.URL.RequestURI())
		w.Header().Set("ETag", `"new-etag"`)
		switch {
		case r.Method == "PATCH":
			if r.Header.Get("If-Match") != `"old-etag"` {
				t.Error("ETag missing")
			}
			_, _ = io.WriteString(w, `{"agent_id":"`+testPlatformAgentID+`","agent_name":"Updated","create_ts":1,"update_ts":2}`)
		case strings.HasSuffix(r.URL.Path, ":stop"):
			_, _ = io.WriteString(w, `{"agent_session_id":"`+testPlatformSessionID+`","create_ts":1,"status":"stopping","stop_ts":null,"failure":null}`)
		case strings.HasSuffix(r.URL.Path, ":interrupt"):
			_, _ = io.WriteString(w, `{"agent_session_id":"`+testPlatformSessionID+`","channel":"test","start_ts":1}`)
		default:
			_, _ = io.WriteString(w, `{"data":{"count":0,"list":[]},"has_more":false,"next_cursor":null}`)
		}
	}))
	defer server.Close()
	env := map[string]string{"AGORA_HOME": t.TempDir(), "AGORA_APP_ID": testPlatformAppID, "AGORA_AGENTS_V3_BASE_URL": server.URL, "AGORA_CUSTOMER_ID": "", "AGORA_CUSTOMER_SECRET": "", "AGORA_CONVOAI_TOKEN": "TOKEN_TEST"}
	file := platformRequestFile(t, `{"agent_name":"Updated"}`)
	for _, args := range [][]string{
		{"agent", "update", testPlatformAgentID, "--file", file, "--if-match", `"old-etag"`},
		{"agent", "list", "--limit", "5", "--cursor", "opaque+/="},
		{"session", "stop", testPlatformSessionID},
		{"session", "interrupt", testPlatformSessionID},
	} {
		result := runCLI(t, append(append([]string{"convoai"}, args...), "--json"), cliRunOptions{env: env})
		if result.exitCode != 0 {
			t.Fatal(result.stdout, result.stderr)
		}
	}
	wantPrefix := "/v1/projects/" + testPlatformAppID
	want := []string{"PATCH " + wantPrefix + "/agents/" + testPlatformAgentID, "GET " + wantPrefix + "/agents?cursor=opaque%2B%2F%3D&limit=5", "POST " + wantPrefix + "/sessions/" + testPlatformSessionID + ":stop", "POST " + wantPrefix + "/sessions/" + testPlatformSessionID + ":interrupt"}
	if strings.Join(requests, "\n") != strings.Join(want, "\n") {
		t.Fatalf("requests: %v", requests)
	}
}

func TestConvoAIExamplesAndMigrationDependency(t *testing.T) {
	for file, opID := range map[string]string{"agent.json": "create-agent", "session.json": "start-session", "speak.json": "speak-session", "inject.json": "inject-session"} {
		data, err := os.ReadFile(filepath.Join("..", "..", "examples", "convoai", file))
		if err != nil {
			t.Fatal(err)
		}
		var body any
		if err = json.Unmarshal(data, &body); err != nil {
			t.Fatal(err)
		}
		if err = convoAIValidateBody(platformOperation(t, opID), body); err != nil {
			t.Fatal(file, err)
		}
	}
	result := runCLI(t, []string{"convoai", "migrate", "--json"}, cliRunOptions{env: map[string]string{"AGORA_HOME": t.TempDir()}})
	if result.exitCode != 1 || !strings.Contains(result.stdout, "CONVOAI_MIGRATION_UNAVAILABLE") {
		t.Fatal(result.stdout, result.stderr)
	}
}

func platformOperation(t *testing.T, id string) convoAIOperation {
	t.Helper()
	c, err := convoAIContractOnce()
	if err != nil {
		t.Fatal(err)
	}
	for _, op := range c.Operations {
		if op.ID == id {
			return op
		}
	}
	t.Fatalf("missing operation %s", id)
	return convoAIOperation{}
}

func TestConvoAIAllOperationsAndSchemas(t *testing.T) {
	c, err := convoAIContractOnce()
	if err != nil {
		t.Fatal(err)
	}
	if len(c.Operations) != 36 {
		t.Fatalf("operations: %d", len(c.Operations))
	}
	seen := map[string]bool{}
	for _, op := range c.Operations {
		key := op.Group + " " + op.Verb
		if seen[key] {
			t.Fatal("duplicate", key)
		}
		seen[key] = true
		if op.RequestBody != nil {
			err := convoAIValidateSchema(op.RequestBody.Content["application/json"].Schema, map[string]any{})
			if err != nil && strings.Contains(err.Error(), "compiled") {
				t.Fatalf("%s: %v", op.ID, err)
			}
		}
	}
}

func TestConvoAIRequestValidation(t *testing.T) {
	cases := []struct {
		name, operation, body string
		valid                 bool
	}{
		{"managed default", "create-agent", `{"agent_name":"Support"}`, true},
		{"legacy join", "create-agent", `{"agent_name":"Support","properties":{"channel":"old"}}`, false},
		{"legacy agent id", "start-session", `{"agent_id":"` + testPlatformSessionID + `","transport":{"type":"rtc","channel":"demo","subscribe_uids":["2"]}}`, false},
		{"saved session", "start-session", `{"agent_id":"` + testPlatformAgentID + `","transport":{"type":"rtc","channel":"demo","subscribe_uids":["2"]}}`, true},
		{"multiple subscribers", "start-session", `{"agent_id":"` + testPlatformAgentID + `","transport":{"type":"rtc","channel":"demo","subscribe_uids":["2","3"]}}`, false},
		{"wildcard", "start-session", `{"agent_id":"` + testPlatformAgentID + `","transport":{"type":"rtc","channel":"demo","subscribe_uids":["*"]}}`, false},
		{"realtime", "create-agent", `{"agent_name":"Support","pipeline":{"mode":"realtime","mllm":{"vendor":"openai","credential":{"mode":"byok","fields":{"api_key":"$secrets.models.key"}}}}}`, true},
		{"saved secret", "create-agent", `{"agent_name":"Support","pipeline":{"mode":"realtime","mllm":{"vendor":"openai","credential":{"mode":"byok","fields":{"api_key":"DO_NOT_PRINT_SECRET"}}}}}`, false},
		{"ephemeral secret", "start-ephemeral-session", `{"agent":{"pipeline":{"mode":"realtime","mllm":{"vendor":"openai","credential":{"mode":"byok","fields":{"api_key":"DO_NOT_PRINT_SECRET"}}}}},"transport":{"type":"rtc","channel":"demo","subscribe_uids":["2"]}}`, true},
		{"missing Azure endpoint", "create-agent", `{"agent_name":"Support","pipeline":{"mode":"realtime","mllm":{"vendor":"azure","credential":{"mode":"byok","fields":{"api_key":"$secrets.models.key"}}}}}`, false},
		{"speak", "speak-session", `{"text":"hello"}`, true},
		{"UTF8 bytes", "speak-session", `{"text":"` + strings.Repeat("界", 180) + `"}`, false},
		{"inject assistant", "inject-session", `{"messages":[{"role":"assistant","content":"hello"}]}`, false},
		{"patch messages", "update-session", `{"agent":{"overrides":{"messages":[]}}}`, true},
		{"patch both models", "update-session", `{"agent":{"overrides":{"pipeline":{"llm":{"params":{}},"mllm":{"params":{}}}}}}`, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var body any
			if err := json.Unmarshal([]byte(tc.body), &body); err != nil {
				t.Fatal(err)
			}
			err := convoAIValidateBody(platformOperation(t, tc.operation), body)
			if (err == nil) != tc.valid {
				t.Fatalf("valid=%v: %v", tc.valid, err)
			}
			if err != nil && strings.Contains(err.Error(), "DO_NOT_PRINT_SECRET") {
				t.Fatal("secret in validation error")
			}
		})
	}
}

func TestConvoAIHTTPAndIdentifierContract(t *testing.T) {
	var gotMethod, gotPath, gotAuth, gotKey string
	var gotBody map[string]any
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod, gotPath, gotAuth, gotKey = r.Method, r.URL.Path, r.Header.Get("Authorization"), r.Header.Get("Idempotency-Key")
		if err := json.NewDecoder(r.Body).Decode(&gotBody); err != nil {
			t.Error(err)
		}
		w.Header().Set("Agora-Request-Id", "request-123")
		w.WriteHeader(http.StatusCreated)
		_, _ = io.WriteString(w, `{"agent_session_id":"`+testPlatformSessionID+`","create_ts":123,"status":"running","stop_ts":null,"failure":null}`)
	}))
	defer server.Close()
	file := platformRequestFile(t, `{"agent_id":"`+testPlatformAgentID+`","transport":{"type":"rtc","channel":"demo","subscribe_uids":["2"]}}`)
	result := runCLI(t, []string{"convoai", "session", "start", "--file", file, "--idempotency-key", "test-123", "--json"}, cliRunOptions{env: map[string]string{"AGORA_HOME": t.TempDir(), "AGORA_APP_ID": testPlatformAppID, "AGORA_AGENTS_V3_BASE_URL": server.URL, "AGORA_CUSTOMER_ID": "customer", "AGORA_CUSTOMER_SECRET": "DO_NOT_PRINT_SECRET", "AGORA_CONVOAI_TOKEN": ""}})
	if result.exitCode != 0 {
		t.Fatal(result.stdout, result.stderr)
	}
	if gotMethod != "POST" || gotPath != "/v1/projects/"+testPlatformAppID+"/sessions" || !strings.HasPrefix(gotAuth, "Basic ") || gotKey != "test-123" || gotBody["agent_id"] != testPlatformAgentID {
		t.Fatalf("request mismatch: %s %s key=%s", gotMethod, gotPath, gotKey)
	}
	if !strings.Contains(result.stdout, `"agent_session_id":"`+testPlatformSessionID+`"`) || strings.Contains(result.stdout+result.stderr, "DO_NOT_PRINT_SECRET") {
		t.Fatal(result.stdout, result.stderr)
	}
}

func TestConvoAIDryRunAndAuthFailures(t *testing.T) {
	file := platformRequestFile(t, `{"agent_name":"Support"}`)
	env := map[string]string{"AGORA_HOME": t.TempDir(), "AGORA_APP_ID": "", "AGORA_CONVOAI_TOKEN": "", "AGORA_CUSTOMER_ID": "", "AGORA_CUSTOMER_SECRET": ""}
	result := runCLI(t, []string{"convoai", "agent", "create", "--file", file, "--dry-run", "--json"}, cliRunOptions{env: env})
	if result.exitCode != 0 || !strings.Contains(result.stdout, `"valid":true`) {
		t.Fatal(result.stdout, result.stderr)
	}
	result = runCLI(t, []string{"convoai", "agent", "list", "--json"}, cliRunOptions{env: env})
	if result.exitCode != 3 || !strings.Contains(result.stdout, `AUTH_UNAUTHENTICATED`) {
		t.Fatalf("exit=%d %s %s", result.exitCode, result.stdout, result.stderr)
	}
	result = runCLI(t, []string{"convoai", "session", "get", testPlatformAgentID, "--dry-run", "--json"}, cliRunOptions{env: env})
	if result.exitCode == 0 {
		t.Fatal("saved agent UUID accepted as session ID")
	}
	result = runCLI(t, []string{"convoai", "agent", "update", testPlatformAgentID, "--file", file, "--dry-run", "--json"}, cliRunOptions{env: env})
	if result.exitCode == 0 || !strings.Contains(result.stdout, "If-Match") {
		t.Fatal(result.stdout, result.stderr)
	}
}

func TestConvoAIErrorAndRedirectSafety(t *testing.T) {
	for _, status := range []int{301, 401, 403, 404, 409, 412, 429, 500, 200} {
		t.Run(http.StatusText(status), func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Location", "https://example.com/stolen")
				w.Header().Set("Agora-Request-Id", "request-safe")
				w.WriteHeader(status)
				_, _ = io.WriteString(w, `{"detail":"DO_NOT_PRINT_SECRET","reason":"DO_NOT_PRINT_SECRET"}`)
			}))
			defer server.Close()
			result := runCLI(t, []string{"convoai", "agent", "get", testPlatformAgentID, "--json"}, cliRunOptions{env: map[string]string{"AGORA_HOME": t.TempDir(), "AGORA_APP_ID": testPlatformAppID, "AGORA_AGENTS_V3_BASE_URL": server.URL, "AGORA_CUSTOMER_ID": "", "AGORA_CUSTOMER_SECRET": "", "AGORA_CONVOAI_TOKEN": "TEST_TOKEN"}})
			if result.exitCode == 0 || strings.Contains(result.stdout+result.stderr, "DO_NOT_PRINT_SECRET") {
				t.Fatal(result.stdout, result.stderr)
			}
			if status == 401 && result.exitCode != 3 {
				t.Fatalf("auth exit=%d", result.exitCode)
			}
		})
	}
}

func TestConvoAIRejectsPreviewBeforeAuthentication(t *testing.T) {
	for _, endpoint := range []string{"https://preview.ai.agora.io", "https://PREVIEW.AI.AGORA.IO.:443/"} {
		for _, useEnv := range []bool{false, true} {
			env := map[string]string{"AGORA_HOME": t.TempDir(), "AGORA_CUSTOMER_ID": "", "AGORA_CUSTOMER_SECRET": "", "AGORA_CONVOAI_TOKEN": "", "AGORA_AGENTS_V3_BASE_URL": ""}
			args := []string{"convoai", "agent", "list", "--json"}
			if useEnv {
				env["AGORA_AGENTS_V3_BASE_URL"] = endpoint
			} else {
				args = append(args, "--endpoint", endpoint)
			}
			result := runCLI(t, args, cliRunOptions{env: env})
			if result.exitCode != 1 || !strings.Contains(result.stdout, "CONVOAI_INVALID_CONFIG") || !strings.Contains(result.stdout, "Preview is incompatible") {
				t.Fatal(result.stdout, result.stderr)
			}
		}
	}
}

func TestConvoAIUnexpectedStartResponseDoesNotRetry(t *testing.T) {
	for _, status := range []int{http.StatusOK, http.StatusCreated} {
		t.Run(http.StatusText(status), func(t *testing.T) {
			requests := 0
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				requests++
				if r.Header.Get("Idempotency-Key") != "original-attempt" {
					t.Error("missing original idempotency key")
				}
				w.Header().Set("Agora-Request-Id", "reconcile-request")
				w.WriteHeader(status)
				_, _ = io.WriteString(w, `{"agent_session_id":"`+testPlatformSessionID+`","status":"RUNNING","create_ts":1,"detail":"DO_NOT_PRINT_SECRET"}`)
			}))
			defer server.Close()
			result := runCLI(t, []string{"convoai", "session", "start", "--file", filepath.Join("..", "..", "examples", "convoai", "session.json"), "--idempotency-key", "original-attempt", "--json"}, cliRunOptions{env: map[string]string{"AGORA_HOME": t.TempDir(), "AGORA_APP_ID": testPlatformAppID, "AGORA_AGENTS_V3_BASE_URL": server.URL, "AGORA_CUSTOMER_ID": "", "AGORA_CUSTOMER_SECRET": "", "AGORA_CONVOAI_TOKEN": "TEST_TOKEN"}})
			if requests != 1 || result.exitCode != 1 || !strings.Contains(result.stdout, "CONVOAI_INVALID_RESPONSE") || !strings.Contains(result.stdout, "never a new key") || !strings.Contains(result.stdout, "reconcile-request") || strings.Contains(result.stdout+result.stderr, "DO_NOT_PRINT_SECRET") {
				t.Fatalf("requests=%d %s %s", requests, result.stdout, result.stderr)
			}
		})
	}
}

func TestConvoAISessionStatusFilters(t *testing.T) {
	for _, value := range []string{"running", "running,stopped", "bogus", "running,", "running,bogus"} {
		t.Run(value, func(t *testing.T) {
			valid := value == "running" || value == "running,stopped"
			requests := 0
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				requests++
				values := r.URL.Query()["status"]
				if len(values) != 1 || values[0] != value {
					t.Errorf("unexpected query: %v", values)
				}
				_, _ = io.WriteString(w, `{"data":{"count":0,"list":[]},"has_more":false,"next_cursor":null}`)
			}))
			defer server.Close()
			env := map[string]string{"AGORA_HOME": t.TempDir(), "AGORA_APP_ID": testPlatformAppID, "AGORA_AGENTS_V3_BASE_URL": server.URL, "AGORA_CUSTOMER_ID": "", "AGORA_CUSTOMER_SECRET": "", "AGORA_CONVOAI_TOKEN": "TEST_TOKEN"}
			for _, dry := range []bool{true, false} {
				args := []string{"convoai", "session", "list", "--status", value, "--json"}
				if dry {
					args = append(args, "--dry-run")
				}
				result := runCLI(t, args, cliRunOptions{env: env})
				if (result.exitCode == 0) != valid {
					t.Fatal(result.stdout, result.stderr)
				}
				if !valid && !strings.Contains(result.stdout, "CONVOAI_INVALID_CONFIG") {
					t.Fatal(result.stdout)
				}
				if dry && requests != 0 {
					t.Fatal("dry run made a request")
				}
			}
			want := 0
			if valid {
				want = 1
			}
			if requests != want {
				t.Fatalf("requests=%d want=%d", requests, want)
			}
		})
	}
}

func TestConvoAILatestContractValidation(t *testing.T) {
	cases := []struct {
		name, op, body string
		valid          bool
	}{
		{"two hour session", "start-session", `{"agent_id":"` + testPlatformAgentID + `","transport":{"type":"rtc","channel":"demo","subscribe_uids":["2"]},"lifecycle":{"max_duration_ms":7200000}}`, true},
		{"72 hour limit", "start-session", `{"agent_id":"` + testPlatformAgentID + `","transport":{"type":"rtc","channel":"demo","subscribe_uids":["2"]},"lifecycle":{"max_duration_ms":259200000}}`, true},
		{"over 72 hours", "start-session", `{"agent_id":"` + testPlatformAgentID + `","transport":{"type":"rtc","channel":"demo","subscribe_uids":["2"]},"lifecycle":{"max_duration_ms":259200001}}`, false},
		{"null create pipeline", "create-agent", `{"agent_name":"Demo","pipeline":null}`, false},
		{"empty create pipeline", "create-agent", `{"agent_name":"Demo","pipeline":{}}`, false},
		{"clear update fields", "update-agent", `{"instructions":null,"messages":null,"greeting":null,"filler_words":null,"variables":null}`, true},
		{"clear variable options", "update-agent", `{"variables":{"plan":{"options":null,"description":null}}}`, true},
		{"null update pipeline", "update-agent", `{"pipeline":null}`, false},
		{"null agent name", "update-agent", `{"agent_name":null}`, false},
		{"clear inbound", "update-number", `{"inbound":null}`, true},
		{"null number", "update-number", `{"number":null}`, false},
		{"realtime turn detection", "create-agent", `{"agent_name":"Demo","pipeline":{"mode":"realtime","mllm":{"vendor":"openai","credential":{"mode":"byok"}},"turn_detection":{"type":"server_vad","start_of_speech_sensitivity":"high"},"silence_config":{"enabled":true,"timeout_ms":1000,"action":"speak","content":"Hello"}}}`, true},
		{"nested realtime turn detection", "create-agent", `{"agent_name":"Demo","pipeline":{"mode":"realtime","mllm":{"vendor":"openai","credential":{"mode":"byok"},"turn_detection":{"type":"server_vad"}}}}`, false},
		{"extensible vendor", "create-agent", `{"agent_name":"Demo","pipeline":{"mode":"realtime","mllm":{"vendor":"future-provider","credential":{"mode":"byok"}}}}`, true},
		{"empty vendor", "create-agent", `{"agent_name":"Demo","pipeline":{"mode":"realtime","mllm":{"vendor":"","credential":{"mode":"byok"}}}}`, false},
		{"realtime metadata", "create-agent", `{"agent_name":"Demo","pipeline":{"mode":"realtime","mllm":{"vendor":"openai","credential":{"mode":"byok"},"headers":{"X-Trace":"trace"}}}}`, true},
		{"realtime secret header", "create-agent", `{"agent_name":"Demo","pipeline":{"mode":"realtime","mllm":{"vendor":"openai","credential":{"mode":"byok"},"headers":{"X-Api-Key":"$secrets.model.key"}}}}`, false},
		{"realtime referenced header", "create-agent", `{"agent_name":"Demo","pipeline":{"mode":"realtime","mllm":{"vendor":"openai","credential":{"mode":"byok"},"headers":{"X-Trace":"$secrets.model.key"}}}}`, false},
		{"live voice update", "update-session", `{"agent":{"overrides":{"pipeline":{"mllm":{"params":{"voice":"coral"}}}}}}`, true},
		{"launch only update", "update-session", `{"agent":{"overrides":{"pipeline":{"mllm":{"params":{"project_id":"project"}}}}}}`, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var body any
			if err := json.Unmarshal([]byte(tc.body), &body); err != nil {
				t.Fatal(err)
			}
			err := convoAIValidateBody(platformOperation(t, tc.op), body)
			if (err == nil) != tc.valid {
				t.Fatalf("valid=%v err=%v", tc.valid, err)
			}
		})
	}
}

func TestConvoAIHistoryCommand(t *testing.T) {
	for _, status := range []int{200, 401, 403, 404, 409} {
		t.Run(http.StatusText(status), func(t *testing.T) {
			requests := 0
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				requests++
				if r.Method != "GET" || r.URL.Path != "/v1/projects/"+testPlatformAppID+"/sessions/"+testPlatformSessionID+"/history" {
					t.Error(r.Method, r.URL.Path)
				}
				w.Header().Set("Cache-Control", "no-store")
				w.WriteHeader(status)
				if status == 200 {
					_, _ = io.WriteString(w, `{"agent_session_id":"`+testPlatformSessionID+`","status":"running","items":[{"role":"user","content":"Hello","turn_id":1,"audio_processing_delay_ms":0}]}`)
				} else {
					_, _ = io.WriteString(w, `{"detail":"DO_NOT_PRINT_SECRET"}`)
				}
			}))
			defer server.Close()
			env := map[string]string{"AGORA_HOME": t.TempDir(), "AGORA_APP_ID": testPlatformAppID, "AGORA_AGENTS_V3_BASE_URL": server.URL, "AGORA_CUSTOMER_ID": "", "AGORA_CUSTOMER_SECRET": "", "AGORA_CONVOAI_TOKEN": "TEST_TOKEN", "DO_NOT_TRACK": "1"}
			result := runCLI(t, []string{"convoai", "session", "history", testPlatformSessionID, "--json"}, cliRunOptions{env: env})
			if requests != 1 || (result.exitCode == 0) != (status == 200) || strings.Contains(result.stdout+result.stderr, "DO_NOT_PRINT_SECRET") {
				t.Fatal(result.stdout, result.stderr)
			}
			if status == 200 && (!strings.Contains(result.stdout, `"command":"convoai session history"`) || !strings.Contains(result.stdout, `"content":"Hello"`)) {
				t.Fatal(result.stdout)
			}
			if status == 401 && result.exitCode != 3 {
				t.Fatal(result.exitCode)
			}
			if status == 403 && !strings.Contains(result.stdout, "retention none") {
				t.Fatal(result.stdout)
			}
			if status == 409 && !strings.Contains(result.stdout, "running session") {
				t.Fatal(result.stdout)
			}
		})
	}
}

func TestConvoAIPinnedRequestExamples(t *testing.T) {
	var doc struct {
		Paths map[string]map[string]struct {
			ID          string `json:"operationId"`
			RequestBody struct {
				Content map[string]struct {
					Example  any `json:"example"`
					Examples map[string]struct {
						Value any `json:"value"`
					} `json:"examples"`
				} `json:"content"`
			} `json:"requestBody"`
		} `json:"paths"`
	}
	if err := json.Unmarshal(convoAISpec, &doc); err != nil {
		t.Fatal(err)
	}
	count := 0
	for _, methods := range doc.Paths {
		for _, operation := range methods {
			media := operation.RequestBody.Content["application/json"]
			examples := []any{}
			if media.Example != nil {
				examples = append(examples, media.Example)
			}
			for _, example := range media.Examples {
				if example.Value != nil {
					examples = append(examples, example.Value)
				}
			}
			for _, example := range examples {
				count++
				if err := convoAIValidateBody(platformOperation(t, operation.ID), example); err != nil {
					t.Errorf("%s example: %v", operation.ID, err)
				}
			}
		}
	}
	if count == 0 {
		t.Fatal("no upstream request examples checked")
	}
}

func TestConvoAISessionListGAFlags(t *testing.T) {
	for _, tc := range []struct {
		args  []string
		valid bool
	}{
		{[]string{"--limit", "200"}, true},
		{[]string{"--limit", "201"}, false},
		{[]string{"--order", "desc"}, false},
	} {
		args := append([]string{"convoai", "session", "list", "--dry-run", "--json"}, tc.args...)
		result := runCLI(t, args, cliRunOptions{env: map[string]string{"AGORA_HOME": t.TempDir(), "AGORA_AGENTS_V3_BASE_URL": "", "AGORA_APP_ID": "", "DO_NOT_TRACK": "1"}})
		if (result.exitCode == 0) != tc.valid {
			t.Fatal(result.stdout, result.stderr)
		}
	}
}

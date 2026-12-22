package cli

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
)

// These tests verify CLI wire behavior against a local server, not service acceptance.
func TestConvoAIAcceptanceWrites(t *testing.T) {
	cases := []struct {
		name               string
		args               []string
		method, path, body string
		status             int
		response           string
	}{
		{"inject-session", []string{"session", "inject", "abcdefghijklmnopqrstuv0123456789"}, "POST", "/v1/projects/0123456789abcdef0123456789abcdef/sessions/abcdefghijklmnopqrstuv0123456789:inject", `{"messages": [{"role": "user", "content": "When can I collect my order?"}], "if_busy": "queue"}`, 200, `{"agent_session_id": "a42ac95tp25py49fc37hp94vm67ht52h", "channel": "support-4821", "start_ts": 1737111452}`},
		{"create-secret-set", []string{"secret", "create"}, "POST", "/v1/projects/0123456789abcdef0123456789abcdef/secrets", `{"name": "support_prod", "secrets": {"asr": "<your_asr_api_key>", "llm": "<your_llm_api_key>", "tts": "<your_tts_api_key>"}}`, 201, `{"name": "support_prod", "keys": ["asr", "llm", "tts"], "create_ts": 1789898400, "update_ts": 1789898400}`},
		{"set-secret-key", []string{"secret", "set-key", "support_prod", "llm"}, "PUT", "/v1/projects/0123456789abcdef0123456789abcdef/secrets/support_prod/keys/llm", `{"value": "<your_new_llm_api_key>"}`, 200, `{"key": "llm"}`},
		{"delete-secret-set", []string{"secret", "delete", "support_prod", "--if-match", "\"revision\""}, "DELETE", "/v1/projects/0123456789abcdef0123456789abcdef/secrets/support_prod", ``, 200, `{"deleted": true}`},
		{"create-campaign", []string{"campaign", "create"}, "POST", "/v1/projects/0123456789abcdef0123456789abcdef/campaigns", `{"name": "q3-renewals", "agent_id": "3f6c2a9e-8d1b-4e7a-9c55-0b2f7d1e4a10", "transport": {"type": "telephony", "from": "92e68758-3d3a-4f27-8b93-3fd8d834467c"}, "contacts": [{"phone": "+12025550123", "values": {"name": "Ava", "renewal_year": 2027}}], "lifecycle": {"idle_timeout_ms": 30000}, "pacing": {"max_concurrent": 10, "max_calls_per_second": 2}, "schedule": {"mode": "scheduled", "timezone": "America/New_York", "start": "2026-11-02T09:00", "end": "2026-11-13T17:00", "days": [{"weekday": "mon", "ranges": [{"start": "09:00", "end": "12:00"}, {"start": "13:00", "end": "17:00"}]}, {"weekday": "wed", "ranges": [{"start": "09:00", "end": "17:00"}]}]}}`, 201, `{"campaign_id": "b4f0581e-f138-43a2-851c-a8f8d228bb37", "name": "q3-renewals", "status": "scheduled", "agent_id": "3f6c2a9e-8d1b-4e7a-9c55-0b2f7d1e4a10", "transport": {"type": "telephony", "from": ["92e68758-3d3a-4f27-8b93-3fd8d834467c"]}, "lifecycle": {"idle_timeout_ms": 30000, "max_duration_ms": 300000, "graceful_stop": {"enabled": false, "timeout_ms": 30000}}, "schedule": {"mode": "scheduled", "timezone": "America/New_York", "start": "2026-11-02T09:00", "end": "2026-11-13T17:00"}, "counts": {"contacts": 1, "pending": 1, "calling": 0, "completed": 0, "failed": 0, "canceled": 0}, "create_ts": 1787673602, "start_ts": null, "complete_ts": null, "failure": null}`},
		{"pause-campaign", []string{"campaign", "pause", "12345678-1234-4234-8234-123456789abc"}, "POST", "/v1/projects/0123456789abcdef0123456789abcdef/campaigns/12345678-1234-4234-8234-123456789abc:pause", ``, 200, `{"campaign_id": "b4f0581e-f138-43a2-851c-a8f8d228bb37", "name": "q3-renewals", "status": "paused", "agent_id": "3f6c2a9e-8d1b-4e7a-9c55-0b2f7d1e4a10", "transport": {"type": "telephony", "from": ["92e68758-3d3a-4f27-8b93-3fd8d834467c"]}, "lifecycle": {"idle_timeout_ms": 30000, "max_duration_ms": 300000, "graceful_stop": {"enabled": false, "timeout_ms": 30000}}, "schedule": {"mode": "scheduled", "timezone": "America/New_York", "start": "2026-11-02T09:00", "end": "2026-11-13T17:00"}, "counts": {"contacts": 1, "pending": 1, "calling": 0, "completed": 0, "failed": 0, "canceled": 0}, "create_ts": 1787673602, "start_ts": null, "complete_ts": null, "failure": null}`},
		{"resume-campaign", []string{"campaign", "resume", "12345678-1234-4234-8234-123456789abc"}, "POST", "/v1/projects/0123456789abcdef0123456789abcdef/campaigns/12345678-1234-4234-8234-123456789abc:resume", ``, 200, `{"campaign_id": "b4f0581e-f138-43a2-851c-a8f8d228bb37", "name": "q3-renewals", "status": "running", "agent_id": "3f6c2a9e-8d1b-4e7a-9c55-0b2f7d1e4a10", "transport": {"type": "telephony", "from": ["92e68758-3d3a-4f27-8b93-3fd8d834467c"]}, "lifecycle": {"idle_timeout_ms": 30000, "max_duration_ms": 300000, "graceful_stop": {"enabled": false, "timeout_ms": 30000}}, "schedule": {"mode": "scheduled", "timezone": "America/New_York", "start": "2026-11-02T09:00", "end": "2026-11-13T17:00"}, "counts": {"contacts": 1, "pending": 1, "calling": 0, "completed": 0, "failed": 0, "canceled": 0}, "create_ts": 1787673602, "start_ts": null, "complete_ts": null, "failure": null}`},
		{"cancel-campaign", []string{"campaign", "cancel", "12345678-1234-4234-8234-123456789abc"}, "POST", "/v1/projects/0123456789abcdef0123456789abcdef/campaigns/12345678-1234-4234-8234-123456789abc:cancel", ``, 200, `{"campaign_id": "b4f0581e-f138-43a2-851c-a8f8d228bb37", "name": "q3-renewals", "status": "canceled", "agent_id": "3f6c2a9e-8d1b-4e7a-9c55-0b2f7d1e4a10", "transport": {"type": "telephony", "from": ["92e68758-3d3a-4f27-8b93-3fd8d834467c"]}, "schedule": {"mode": "scheduled", "timezone": "America/New_York", "start": "2026-11-02T09:00", "end": "2026-11-13T17:00"}, "counts": {"contacts": 1, "pending": 0, "calling": 0, "completed": 0, "failed": 0, "canceled": 1}, "create_ts": 1787673602, "start_ts": null, "complete_ts": 1787680000, "failure": null}`},
		{"delete-campaign", []string{"campaign", "delete", "12345678-1234-4234-8234-123456789abc"}, "DELETE", "/v1/projects/0123456789abcdef0123456789abcdef/campaigns/12345678-1234-4234-8234-123456789abc", ``, 200, `{"deleted": true}`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			calls := 0
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				calls++
				if r.Method != tc.method || r.URL.Path != tc.path {
					t.Errorf("unexpected wire request: %s %s", r.Method, r.URL.Path)
				}
				raw, _ := io.ReadAll(r.Body)
				if tc.body != "" {
					var got, want any
					if err := json.Unmarshal(raw, &got); err != nil {
						t.Error(err)
					}
					_ = json.Unmarshal([]byte(tc.body), &want)
					if !reflect.DeepEqual(got, want) {
						t.Error("request body changed in transit")
					}
				}
				w.WriteHeader(tc.status)
				_, _ = io.WriteString(w, tc.response)
			}))
			defer server.Close()
			args := append([]string{"convoai"}, tc.args...)
			if tc.body != "" {
				args = append(args, "--file", platformRequestFile(t, tc.body))
			}
			args = append(args, "--json")
			env := map[string]string{"AGORA_HOME": t.TempDir(), "AGORA_APP_ID": testPlatformAppID, "AGORA_AGENTS_V3_BASE_URL": server.URL, "AGORA_CUSTOMER_ID": "", "AGORA_CUSTOMER_SECRET": "", "AGORA_CONVOAI_TOKEN": "SYNTHETIC_TOKEN", "DO_NOT_TRACK": "1"}
			result := runCLI(t, args, cliRunOptions{env: env})
			if result.exitCode != 0 || calls != 1 {
				t.Fatalf("exit=%d requests=%d %s %s", result.exitCode, calls, result.stdout, result.stderr)
			}
			if strings.Contains(result.stdout+result.stderr, "your_asr_api_key") || strings.Contains(result.stdout+result.stderr, "your_new_llm_api_key") {
				t.Fatal("secret echoed")
			}
		})
	}
}

func TestConvoAIAcceptanceWriteConflictsDoNotRetry(t *testing.T) {
	for _, tc := range []struct {
		name          string
		args          []string
		body          string
		status        int
		header, value string
	}{
		{"idempotency conflict", []string{"session", "start", "--idempotency-key", "acceptance-key"}, `{"agent_id":"12345678-1234-4234-8234-123456789abc","transport":{"type":"rtc","channel":"synthetic","subscribe_uids":["2"]}}`, 409, "Idempotency-Key", "acceptance-key"},
		{"stale ETag", []string{"agent", "update", testPlatformAgentID, "--if-match", `"stale"`}, `{"agent_name":"Synthetic"}`, 412, "If-Match", `"stale"`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			calls := 0
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				calls++
				if r.Header.Get(tc.header) != tc.value {
					t.Error("conditional header not preserved")
				}
				w.Header().Set("Agora-Request-Id", "synthetic-request")
				w.WriteHeader(tc.status)
				_, _ = io.WriteString(w, `{"detail":"SYNTHETIC_PRIVATE_VALUE"}`)
			}))
			defer server.Close()
			args := append([]string{"convoai"}, tc.args...)
			args = append(args, "--file", platformRequestFile(t, tc.body), "--json")
			env := map[string]string{"AGORA_HOME": t.TempDir(), "AGORA_APP_ID": testPlatformAppID, "AGORA_AGENTS_V3_BASE_URL": server.URL, "AGORA_CUSTOMER_ID": "", "AGORA_CUSTOMER_SECRET": "", "AGORA_CONVOAI_TOKEN": "SYNTHETIC_TOKEN", "DO_NOT_TRACK": "1"}
			// Repeating is an explicit caller choice; the CLI must neither retry nor change the key/ETag.
			for attempt := 1; attempt <= 2; attempt++ {
				result := runCLI(t, args, cliRunOptions{env: env})
				if result.exitCode != 1 || calls != attempt || strings.Contains(result.stdout+result.stderr, "SYNTHETIC_PRIVATE_VALUE") || !strings.Contains(result.stdout, "synthetic-request") {
					t.Fatalf("exit=%d calls=%d %s %s", result.exitCode, calls, result.stdout, result.stderr)
				}
			}
		})
	}
}

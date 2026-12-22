package cli

import (
	"net/url"
	"regexp"
	"strings"

	"github.com/spf13/cobra"
)

var convoAISecretRef = regexp.MustCompile(`^\$secrets\.[A-Za-z0-9_-]+\.[A-Za-z0-9_]+$`)

func convoAIValidateBody(op convoAIOperation, body any) error {
	object := body.(map[string]any)
	if op.Group == "agent" || op.Verb == "start" || op.Verb == "start-ephemeral" {
		for _, field := range []string{"properties", "parameters", "advanced_features", "channel", "token", "agent_rtc_uid", "remote_rtc_uids", "idle_timeout", "sal"} {
			if _, present := object[field]; present {
				return convoAIInvalid("Legacy field " + field + " is not a V3 request field. Preserve this file and use the approved engineering migrator; transport and lifecycle settings belong to the session, while model configuration belongs to the agent pipeline.")
			}
		}
	}
	schema := op.RequestBody.Content["application/json"].Schema
	if err := convoAIValidateSchemaMode(schema, body, true); err != nil {
		return err
	}
	if op.Group == "agent" || op.Verb == "start-ephemeral" {
		agent := object
		if op.Verb == "start-ephemeral" {
			agent, _ = object["agent"].(map[string]any)
		}
		if err := convoAIValidateAgent(agent, op.Group == "agent"); err != nil {
			return err
		}
	}
	if transport, ok := object["transport"].(map[string]any); ok && transport["type"] == "rtc" {
		if subscribers, ok := transport["subscribe_uids"].([]any); ok {
			for _, uid := range subscribers {
				if uid == "*" || uid == "0" {
					return convoAIInvalid("RTC transport requires one explicit nonzero subscriber UID; wildcards are unsupported.")
				}
				if transport["uid"] != nil && transport["uid"] == uid {
					return convoAIInvalid("RTC agent UID must differ from the subscriber UID.")
				}
			}
		}
	}
	if op.Verb == "speak" {
		if text, ok := object["text"].(string); ok && len(text) > 512 {
			return convoAIInvalid("Speech text must not exceed 512 UTF-8 bytes.")
		}
	}
	if op.Group == "session" && op.Verb == "update" {
		agent, _ := object["agent"].(map[string]any)
		overrides, _ := agent["overrides"].(map[string]any)
		pipeline, _ := overrides["pipeline"].(map[string]any)
		if pipeline["llm"] != nil && pipeline["mllm"] != nil {
			return convoAIInvalid("Update either llm or mllm for a running session, not both.")
		}
	}
	return nil
}

func convoAIValidateAgent(agent map[string]any, saved bool) error {
	pipeline, _ := agent["pipeline"].(map[string]any)
	if pipeline == nil {
		return nil
	}
	for _, field := range []string{"parameters", "advanced_features", "sal", "max_history", "failure_message"} {
		if _, ok := agent[field]; ok {
			return convoAIInvalid("Legacy agent configuration is unsupported. Use the engineering migration tool, then validate the resulting V3 file with --dry-run.")
		}
	}
	if pipeline["mode"] == "realtime" {
		for _, field := range []string{"asr", "llm", "tts"} {
			if _, ok := pipeline[field]; ok {
				return convoAIInvalid("Realtime pipelines cannot include cascaded ASR, LLM or TTS stages.")
			}
		}
	}
	for _, name := range []string{"asr", "llm", "tts", "mllm", "avatar"} {
		stage, _ := pipeline[name].(map[string]any)
		if stage == nil {
			continue
		}
		credential, _ := stage["credential"].(map[string]any)
		fields, _ := credential["fields"].(map[string]any)
		if saved {
			for _, value := range fields {
				text, ok := value.(string)
				if !ok || !convoAISecretRef.MatchString(text) {
					return convoAIInvalid("Saved agents require $secrets.<set>.<key> references for provider credentials. Create a secret set first, or use an ephemeral session.")
				}
			}
			if endpoint, ok := stage["url"].(string); ok {
				u, err := url.Parse(endpoint)
				if err != nil || u.User != nil || u.RawQuery != "" {
					return convoAIInvalid("Saved provider URLs must not contain credentials or query parameters; use secret references.")
				}
			}
		}
		if name == "mllm" {
			vendor, _ := stage["vendor"].(string)
			endpoint, _ := stage["url"].(string)
			if vendor == "azure" && endpoint == "" {
				return convoAIInvalid("Azure realtime requires a wss:// resource endpoint in pipeline.mllm.url.")
			}
			if endpoint != "" {
				u, err := url.Parse(endpoint)
				if err != nil || u.Scheme != "wss" || u.Host == "" || (u.Port() != "" && u.Port() != "443") || u.User != nil {
					return convoAIInvalid("Realtime endpoint must use wss:// on port 443 without user credentials.")
				}
				if vendor == "gemini" || vendor == "vertexai" {
					return convoAIInvalid("Gemini and Vertex AI realtime use provider-managed endpoints; omit pipeline.mllm.url.")
				}
			}
		}
		if headers, ok := stage["headers"].(map[string]any); ok {
			for key, value := range headers {
				lower := strings.ToLower(key)
				if name == "mllm" {
					text, _ := value.(string)
					if strings.Contains(text, "$secrets.") || strings.Contains(lower, "key") || strings.Contains(lower, "token") || strings.Contains(lower, "secret") || strings.Contains(lower, "password") || strings.Contains(lower, "credential") || lower == "cookie" || lower == "authorization" || lower == "proxy-authorization" {
						return convoAIInvalid("Realtime provider headers accept only non-sensitive metadata, without credentials or secret references. Use credential.fields for provider authentication.")
					}
				}
				if lower == "authorization" || lower == "host" || lower == "content-length" {
					return convoAIInvalid("Provider authentication and transport headers are reserved; use credential.fields.")
				}
				if strings.Contains(lower, "key") || strings.Contains(lower, "token") || strings.Contains(lower, "secret") {
					text, _ := value.(string)
					if !convoAISecretRef.MatchString(text) {
						return convoAIInvalid("Credential-like provider headers require a whole $secrets.<set>.<key> reference.")
					}
				}
			}
		}
	}
	return nil
}

func (a *App) buildConvoAIMigrateCommand() *cobra.Command {
	return &cobra.Command{Use: "migrate", Short: "Explain the dependency on the engineering V3 configuration migrator", Args: cobra.NoArgs, RunE: func(*cobra.Command, []string) error {
		return &cliError{Code: "CONVOAI_MIGRATION_UNAVAILABLE", Message: "The engineering legacy-to-V3 migration utility is not bundled or available through a documented CLI interface. Preserve your original configuration, run the approved engineering migrator separately, then validate its output with `agora convoai agent create --file migrated.json --dry-run --json` (or session start-ephemeral for inline configurations). No files were changed."}
	}}
}

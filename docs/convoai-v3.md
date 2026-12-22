---
title: Conversational AI V3
---

# Conversational AI V3

`agora convoai` manages saved agent configurations and the sessions that run them.
Saving an agent does not start it. `agent_id` is a saved resource UUID;
`agent_session_id` is the separate 32-character ID returned when a session starts.

The CLI uses the engineering V3 contract pinned in
`internal/cli/convoai/openapi.json`. Inspect it offline with
`agora convoai schema --json`. The public website can lag this contract.

## Authentication and project selection

Set `AGORA_APP_ID` and either `AGORA_CUSTOMER_ID` plus
`AGORA_CUSTOMER_SECRET`, or `AGORA_CONVOAI_TOKEN`. Supply credentials through a
trusted server environment or secret manager, never command-line arguments or
public frontend variables. The token must contain the ConvoAI service grant;
an RTC/client token is insufficient. `agora login` authenticates Console project
selection, not the Platform REST API.

`--app-id` overrides `AGORA_APP_ID`. Alternatively, use `--project <name-or-id>`
to resolve an App ID through Console login. With neither, the normal local/global
project context applies when `AGORA_APP_ID` is unset. Do not combine `--app-id`
and `--project`.

V3 uses the global origin `https://agents.api.agora.io`. An approved alternative
GA-compatible test origin can be selected with `--endpoint` or
`AGORA_AGENTS_V3_BASE_URL`. The CLI does not infer a gateway from model names or
Console regions. Only origins are accepted, without paths or query
strings. HTTPS is required except for loopback mock servers. Redirects are not
followed with credentials.

`--endpoint` selects a GA-compatible origin, not an API compatibility mode.
Preview (`preview.ai.agora.io`) is unsupported and rejected before authentication
or network access. Preview differs in its `/conversational-ai` prefix, session
creation status, status casing, and action routes. Adding a prefix through a
proxy is insufficient and can cause a successful session start to be reported
as a contract error. The CLI retains the pinned GA contract rather than treating
Preview responses as GA validation.

If a mutation returns `CONVOAI_INVALID_RESPONSE` or `CONVOAI_CONNECTION_FAILED`,
it may already have succeeded. Do not automatically repeat it. Reconcile session
starts using `session list` and `session get` on a verified compatible service;
if retrying, reuse the original idempotency key and identical request. A new key
can create a second session. If responses cannot be read, ask the service owner
to reconcile using the request ID before retrying. Raw invalid response bodies
are withheld because they may contain credentials.

Use the global GA origin with TLS verification enabled. Never disable certificate verification or substitute Preview.

## Save and run an agent

Start with `examples/convoai/agent.json`, which uses the managed default pipeline:

```json
{
  "agent_name": "Support",
  "instructions": "Help the caller with their questions. Do not invent account details."
}
```

Validate without credentials or network access, then save:

```sh
agora convoai agent create --file examples/convoai/agent.json --dry-run --json
agora convoai agent create --file examples/convoai/agent.json --json
agora convoai agent list --limit 20 --json
```

Read `data.body.agent_id` from the create result. Put that UUID in the `agent_id`
field of `examples/convoai/session.json`, choose a channel and one subscriber UID,
and optionally supply the agent's RTC token in `transport.token`. The service
generates one when omitted; the CLI does not generate RTC tokens. Server-generated
tokens expire after 24 hours, so renew `transport.token` before expiry for longer
RTC sessions. Never reuse the
subscriber UID as the agent UID.

```sh
agora convoai session start --file session.json --dry-run --json
agora convoai session start --file session.json --idempotency-key unique-session-attempt --json
agora convoai session get <agent_session_id> --json
agora convoai session speak <agent_session_id> --file examples/convoai/speak.json --json
agora convoai session inject <agent_session_id> --file examples/convoai/inject.json --json
agora convoai session interrupt <agent_session_id> --json
agora convoai session stop <agent_session_id> --json
```

Replace angle-bracket placeholders with returned IDs. Actions acknowledge
acceptance; they do not prove audio playback or completion. Retrieve the session
and use application webhook/client-toolkit observations for runtime debugging.
Statuses include `idle`, `starting`, `running`, `stopping`, `stopped`, and `failed`.
Starting a session returns HTTP 201. Stop/speak/inject/interrupt use colon actions.

For an inline configuration, use `session start-ephemeral`. Provider credentials
in saved agents must be `$secrets.<set>.<key>` references. Create them through
`secret create --file secrets.json`; secret values are write-only. Ephemeral
sessions also accept inline provider credentials. Both cascaded and realtime
pipelines, function tools and MCP server configurations are covered by the pinned
schema. Provider access and remote endpoint policy remain server-side checks.

## Live session history

```sh
agora convoai session history <agent_session_id> --json
```

This performs one read of the running session's conversation window. Replace the
previous view on refresh; do not append snapshots. `data.body.items` contains
user/assistant messages and may be empty. The CLI does not cache or persist the
history. Output contains conversation content, so only redirect it to an intended,
protected destination. A transcript does not prove that the caller heard audio.

Retention `none` disables reads (403). A session that is not running can return
409; check `session get`. Missing/inaccessible sessions return 404. API failures
retain HTTP status/request ID without echoing raw server error bodies.

## Updated GA configuration rules

- Session and call duration limits support up to 72 hours (`259200000` ms).
- Omit `pipeline` to use defaults on creation. Explicit `null` and `{}` are invalid.
- Agent updates can clear `instructions`, `messages`, `greeting`, `variables`,
  and `filler_words` with `null`; `agent_name` and `pipeline` remain non-nullable.
  A variable definition's `options: null` clears its allowed-values constraint.
- `number update` accepts `{"inbound":null}` to disable inbound routing.
- Realtime `turn_detection` and `silence_config` belong on `pipeline`, alongside
  `mllm`. MLLM headers must be non-sensitive metadata, without secret references.
- MLLM vendor names are extensible; schema acceptance does not grant provider
  access. Session updates reject launch-only settings such as `project_id`.
- Session list supports comma-separated `--status` values and a maximum
  `--limit 200`. The obsolete `--order` flag is no longer supported.

## Updates, pagination and errors

Retrieve a saved resource and retain `data.etag`. Pass that value unchanged
through `--if-match` when required. A 412 means someone else changed the resource;
retrieve it again and review the patch. The CLI never automatically overwrites
another writer's change.

`agent update` uses JSON merge patch. `session update` replaces the supplied
messages or model params as a whole. Include the initial system message to retain
instructions. Local validation cannot validate a patch against saved state; the
service is authoritative for resulting configuration validity.

List operations return one page in `data.body`. Pass `next_cursor` as `--cursor`
while `has_more` is true. No mutation retries occur automatically. After an
ambiguous timeout, inspect resources before retrying. Reuse the same idempotency
key for a session start; a conflict does not return the original session result.

JSON results retain the normal CLI envelope, with `data.body`, `data.etag`,
`data.httpStatus`, and `data.requestId`. Error bodies, request payloads and
credential fields are not echoed. Use the request ID for support. Credential,
header, URL, token and encryption fields in successful responses are redacted;
do not treat a GET response as a deployable secret-bearing backup.

Use `--file -` to read JSON from stdin. `--dry-run` validates without login,
network access, resource changes or outputting the supplied body. It does not
check authorization, provider/model availability, quotas or runtime behavior.

## Platform quickstarts

The `platform` scenario is available for Go, Python and Next.js. Conversational AI Next.js quickstarts require Node.js 22 or later. The CLI selects the v3 branch explicitly, independently of the repository default:

```sh
agora quickstart create demo --template go --scenario platform --template-only
agora quickstart create offline --template python --scenario platform --template-only
agora login
agora init demo-web --template nextjs --scenario platform --project my-project
agora quickstart env write demo-web --scenario platform --project my-project --json
```

The full checkout is preserved; run the application from `platform/`:

| Template | Server env | Install | Run |
| --- | --- | --- | --- |
| Go | `platform/.env` | `make install` | `make dev` |
| Python | `platform/.env` | `bun run install` | `bun run dev` |
| Next.js | `platform/.env.local` | `pnpm install --frozen-lockfile` | `pnpm dev` |

Platform setup writes `AGORA_APP_ID` and fills empty REST credential values from
the process environment. Existing customer credentials and unrelated settings
are preserved. Files use owner-only permissions. Missing customer credentials
must be supplied in the server environment; init reports `setup-required` until
they are present. Platform setup does not require an
App Certificate or provision RTC/RTM. `--template-only` performs no project
lookups or env writes. Root RTC env files are untouched. Android and recipe
behavior are unchanged. Omitting the scenario when cloning still selects RTC.

A missing or unsafe `platform/` layout fails with setup guidance;
the CLI never silently switches refs or falls back to the root RTC application.
These quickstarts use Go v3.0.0, Python 3.0.0b1 (beta), and TypeScript ^3.0.0.

## Migrate an existing configuration

There was no legacy Engine lifecycle API in this CLI; existing CLI commands
retain their behavior. For legacy application configurations:

1. Keep the original file in a separate protected backup.
2. Run the engineering team's approved migration utility when its distribution
   and invocation contract are available. This CLI does not invent a converter.
3. Validate the converted request using the target command with `--dry-run`.
4. Review secret references, runtime transport settings, millisecond timeouts,
   data retention and the saved-agent/session ID split before deployment.

`agora convoai migrate` currently returns `CONVOAI_MIGRATION_UNAVAILABLE` without
modifying files. The private SDK builder conversion is not a supported legacy
JSON migration entry point. Integration of the engineering utility remains
a deferred follow-up; it is not included in this release.

## Project region and provider credentials

The CLI uses the project's Console region to select a supported engine default.
Regions without v3 support use v2; explicit or recorded v3, Platform and direct v3
operations remain unavailable there. No operation silently retries in another region.

When the cloned env example declares `AGORA_AREA`, new setup and
`quickstart env write` align that field with the selected Console region. For example, the `cn` context writes `AGORA_AREA=CN`. In the global context,
a previous `CN` value is reset to `US`; otherwise the example's area is preserved.
This updates runtime region configuration, not SDK dependencies or engine metadata.
An existing app without `.agora/engine.json` is not relabeled as v2.

Some regions require your own `LLM_API_KEY` and `TTS_API_KEY`. The CLI never writes
provider key values. Provider-key guidance and `envStatus: credentials-required`
are based on capabilities declared by the cloned env example. Template-only cloning does not write an env file;
follow its instructions to set the area and provider credentials yourself.

Use a quickstart revision that consumes these settings, and follow its README.
A successful scaffold or env write does not prove provider compatibility or live
conversation success. Version-aware recipes use their declared v2 mapping where
v3 is unavailable; the mapping alone is not regional runtime verification.

If the selected revision lacks these env declarations, the CLI preserves its
existing env contract instead of injecting unsupported settings. Follow the
checkout README for setup; a successful clone is not proof the app supports that
region. Follow the setup guidance returned by the CLI for the selected checkout.
V2 remains maintained and receives fixes.

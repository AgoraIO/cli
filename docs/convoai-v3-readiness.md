# Conversational AI V3 release readiness

Reviewed December 17–18, 2026. Branch: `feat/convoai-v3-ga`, based on
`d620e5b` (v0.2.13 preparation). Worktree: `/private/tmp/agora-cli-v3-ga`.

Implementation commits: `2bf94d4` (V3 API) and `e08d826` (Platform quickstarts).

## 1. Executive summary

The branch implements the 35 REST operations in the supplied V3 GA contract and
adds the nested Platform quickstart scenario for Go, Python and Next.js.
Existing CLI workflows remain available. The native binary remains standalone.

**Prepared for engineering review and release-candidate validation, not approved
for GA.** Migration tooling integration and live lifecycle acceptance remain
blocked. SDK/quickstart alignment and distribution work also need completion.
No production resources were changed, no packages or tags were published, and
nothing was pushed.

## 2. Audit and implementation checklist

- [x] Read the CLI contributor instructions and the SDK/quickstart handoff.
- [x] Audit existing commands, BFF clients, project resolution, env handling,
      quickstart registry, MCP, JSON envelopes, tests and release workflows.
- [x] Review the public Platform reference, supplied engineering OpenAPI,
      SDK migration guide, and local Go/Python/TypeScript V3 worktrees.
- [x] Implement all 35 operations in the supplied specification.
- [x] Add request/response validation, correct identifier handling, authentication,
      ETags, idempotency headers, pagination and sanitized errors.
- [x] Locate existing conversion logic and document the unavailable migration
      integration dependency without creating a competing converter.
- [x] Add the Platform scenario using the existing repository/clone system.
- [x] Update help, introspection, completions, examples, in-binary skills,
      command reference, automation contract, error catalog and changelog.
- [x] Run full tests, lint, vet, native build and six-target release compilation.
- [x] Record upstream discrepancies, acceptance gaps and release recommendation.
- [ ] Integrate the approved engineering migration utility when supplied.
- [ ] Run live authenticated lifecycle acceptance in a designated test project.

### Existing API dependencies

Before this branch, the CLI did **not** implement Engine agent/session REST
management or own a legacy Engine configuration schema. Its Conversational AI
references were Console feature provisioning (`convoai`/`convoai-global` UAP
products), project readiness, notification webhook management, external
quickstart repositories, and recipe scaffolding. Those control-plane endpoints
and their project IDs were preserved; they are not obsolete Engine endpoints.

The external quickstarts and SDKs own their application Engine calls. The
Platform scenario selects their nested applications without rewriting the RTC
applications, Android, or recipes. Voice-agent remains the default.

### Sources and contract discrepancies

The source of truth for this implementation is the user-supplied engineering
file `/Users/hermes/Downloads/rest-api-platform.en.yaml`, SHA-256
`64a30e0a03162a4b0b5a52647fc72aeb7c1e3e620e79a4ff4eecf7e33176550a`.
Its lossless JSON conversion is committed under
`internal/cli/convoai/openapi.json`; `SOURCE.md` documents interpretation limits.

Also reviewed:

- [Published Platform reference](https://docs.agora.io/en/api-reference/api-ref/conversational-ai/platform)
- [Published OpenAPI source](https://github.com/AgoraIO/docs-portal/blob/main/content/openapi/conversational-ai/rest-api-platform.en.yaml)
- [Go SDK migration guide](https://github.com/AgoraIO/agora-agents-go/blob/3fb32432451f72a6e599e000afd351af19e35087/docs/guides/v3-preview.md)
- Local SDK release worktrees under `SDK_workspace/.worktrees/v3-dec21`:
  Go `3fb3243`, Python `4b9dc01`, TypeScript `780ccfc`.
- `SDK_workspace/CLI-platform-quickstarts.md` and each quickstart's `v3`
  `platform/README.md`, `platform/env.example`, and file inventory.

The supplied contract specifies global/Japan GA origins, `/v1/projects`,
HTTP 201 session creation, lowercase session statuses, realtime pipelines, and
`:stop`, `:speak`, `:inject`, `:interrupt`. The public reference and inspected SDK
implementations retain older preview defaults and `/sessions/{id}/stop`; the
TypeScript session-start type still has `STARTING | RUNNING`. The CLI follows
the supplied specification rather than copying those older assumptions.

## 3. Changes implemented and feature parity

All API rows below are **new GA functionality**: the existing CLI had no Engine
lifecycle client. “Implemented” means local code and mock/contract validation,
not live service certification.

| Capability | Existing CLI | V3 API | Updated CLI | Status |
| --- | --- | --- | --- | --- |
| Agent create/list/get/update/delete | None | 5 operations; saved UUID | `convoai agent` | Implemented |
| Saved and ephemeral session start | None | Separate `agent_session_id`; HTTP 201 | `session start`, `start-ephemeral` | Implemented |
| Session list/get/update/stop | None | Lowercase state, runtime replacement patches, colon stop | `convoai session` | Implemented |
| Speech, message injection, interruption | None | Colon actions; dispatch receipts | `session speak/inject/interrupt` | Implemented |
| Secret sets and secret keys | None | 8 operations; write-only values | `convoai secret` including set-key/delete-key | Implemented |
| Phone number management | None | 5 operations; SIP/inbound policy | `convoai number` | Implemented |
| Campaign management | None | 8 operations including pause/resume/cancel | `convoai campaign` | Implemented |
| Cascaded/realtime provider configuration | External apps only | ASR/LLM/TTS/MLLM, credentials, tools/MCP | File/stdin request bodies validated against pinned schema | Implemented; provider/model access checked by service |
| Configuration validation | No Engine schema | OpenAPI shapes plus documented rules | Offline `--dry-run`, unknown/deprecated-field checks, saved secret references | Implemented; patch/state constraints remain server-side |
| REST authentication | Console OAuth only | Basic or ConvoAI token | Environment-only credentials; separate from Console login | Implemented |
| Concurrency/idempotency | No Engine behavior | ETags and session idempotency keys | Header flags; no automatic mutation retries | Implemented |
| Pagination | No Engine behavior | Cursor pages | One page per command, explicit `--cursor` | Implemented |
| Debugging | Project/install doctor | Session status/failure and request ID | Session retrieval, HTTP status/request IDs, safe errors | Implemented; no live audio validation |
| Webhook event schemas | Existing project webhook controls | Event schemas included; no receiver endpoint in this contract | Offline schema inspection; existing webhook controls preserved | Optional local receiver/viewer deferred |
| V3 Platform scaffolding | Root RTC apps only | Nested upstream apps | Go/Python/Next.js `--scenario platform`, `init --ref` | Implemented; upstream GA pins pending |
| Existing RTC/Android/recipes | Supported | Separate application workflows | Defaults and layouts preserved | Existing behavior retained and tested |
| Legacy configuration migration | None | Engineering conversion utility | Clear unavailable error; converted files can be validated | Blocked upstream |
| AI coding-agent discovery | Introspection and MCP | N/A | New CLI tree, inherited flags, JSON and completions; Platform/ref through existing MCP tools | Implemented |
| Dedicated MCP tools for the 35 REST operations | None | N/A | CLI commands usable by agents | Optional follow-up |

Implementation details:

- Registry and schemas come from one pinned OpenAPI document. Structured request
  fields are checked strictly; provider-specific open maps remain open. Format
  checks distinguish UUIDs from session IDs. No API-version find-and-replace.
- Environment Basic auth and ConvoAI token auth are mutually exclusive. HTTPS
  is required except loopback tests; credentialed redirects are not followed.
- JSON envelopes retain existing conventions. Auth failures exit 3; API,
  transport and validation failures exit 1. Responses preserve ETag, HTTP status
  and request ID. Raw error bodies and request values are not logged or echoed.
  Sensitive success fields and known request credentials are redacted.
- Files/stdin support non-interactive use. Dry runs perform no login, project
  resolution, network call or resource mutation. No credential values appear in
  command arguments.
- Platform uses the existing registry, repository overrides and clone/ref flow.
  It validates the nested app and env template, rejects symlink escapes, preserves
  RTC files, fills missing customer credentials without replacing existing ones,
  and atomically writes owner-only env files. It skips RTC/RTM provisioning and
  App Certificate requirements. Missing credentials produce setup-required status.
- Platform setup resolves dependency probes and launch paths under `platform/`.
  Template-only clones avoid project lookups and env writes.

## 4. Breaking changes and migration requirements

No existing CLI command or exit-code contract is intentionally broken. Additions
include `convoai`, `platform`, `appDir`/dependency metadata and `init --ref`.
Existing consumers must continue tolerating additive JSON fields.

Applications moving from the old Engine/preview API must change resource IDs,
transport/lifecycle placement, saved credential references, session response
status casing, creation status and action paths. Session patches replace supplied
messages/params; retain the system message when preserving instructions. RTC
subscriber and agent identities must differ. Read [the migration guide](convoai-v3.md).

The Go SDK's private `Agent.toV3` converts SDK builders; it is not an exported
legacy-file converter. Repository, local SDK, and official repository searches
found no supported standalone utility/interface. `convoai migrate` therefore
returns `CONVOAI_MIGRATION_UNAVAILABLE` and changes no files. Do not claim this
implements migration, preservation or dry-run semantics of an unavailable tool.
Preserve originals externally, run the approved utility once available, then
validate its output before deployment.

## 5. Test results and executed commands

Validation ran on macOS arm64. Linux/Windows entries below are cross-compilation,
not runtime tests. The complete tests use local HTTP mocks and local Git fixtures.

| Command/check | Result |
| --- | --- |
| `go test -count=1 ./...` | Passed on host Go 1.27.1; repeated with release toolchain below |
| `PATH=/private/tmp/agora-v3-tools:$PATH make lint` | Passed; golangci-lint v2.12.2, error-code audit, formatting and generated docs |
| `go vet ./...` | Passed; Go type checking is also part of test/build |
| `make build` | Passed |
| `GOTOOLCHAIN=go1.26.12 go test -count=1 ./...` | Passed |
| `GOTOOLCHAIN=go1.26.12 go vet ./...` | Passed |
| `GOTOOLCHAIN=go1.26.12 PATH=/private/tmp/agora-v3-tools:$PATH make lint` | Passed |
| `GOTOOLCHAIN=go1.26.12 make build` | Passed |
| `GOTOOLCHAIN=go1.26.12 /private/tmp/agora-v3-tools/govulncheck ./...` | Passed: 0 reachable vulnerabilities and 0 vulnerable imported packages; 2 findings only in unused module packages |
| `go run ./cmd/gendocs` | Generated reference updated; drift check passed |
| `git diff --check` | Passed |
| 20 request examples extracted from supplied OpenAPI and run through CLI `--dry-run --json` | 20 passed |
| Seven npm package manifests / six optional platform dependencies | Metadata versions and mappings consistent |
| `node --check packaging/npm/agoraio-cli/bin/agora.js` | Failed: entry file absent in baseline main; npm PR dependency, not a passed packaging test |

The initial vulnerability scan under the host Go 1.27.1 reported 17 reachable
standard-library findings. The repository's Go 1.26.12 scan is clean for reachable
code. Candidate build verification explicitly uses Go 1.26.12; do not ship the
initial host-toolchain artifacts.

All six Go 1.26.12 release builds passed. Release build command, executed for
darwin/linux/windows × amd64/arm64:

```sh
GOTOOLCHAIN=go1.26.12 CGO_ENABLED=0 GOOS=<os> GOARCH=<arch> \
  go build -trimpath \
  -ldflags '-s -w -X github.com/AgoraIO/cli/internal/cli.version=0.3.0-rc.1' \
  -o /private/tmp/agora-v3-release-builds-go12612/agora-<os>-<arch> .
```

Coverage includes auth failures, request/response schemas, legacy/invalid fields,
provider secret references, realtime Azure validation, agent/session identifiers,
HTTP 201/lowercase status, optional interrupt body, colon routes, ETags, opaque
cursor encoding, error/redirect safety, stdin, JSON envelopes and credential
redaction. Platform fixtures cover all three templates, root/nested env writes,
missing credentials/certificates, retained values, template-only behavior, refs
v2/v3, mixed layouts, default RTC, symlink rejection, and no RTC/RTM provisioning.
The existing suite covers unchanged Android, recipes and RTC behavior.

## 6. End-to-end validation

Actual network clone smoke commands, run for `go`, `python`, and `nextjs`:

```sh
AGORA_HOME=/private/tmp/agora-v3-smoke-home-<template> DO_NOT_TRACK=1 \
  /private/tmp/agora-cli-v3-ga/agora quickstart create final-<template> \
  --template <template> --scenario platform --ref v3 --template-only \
  --dir /private/tmp/agora-v3-smoke-final-<template> --json
```

All three passed on the final binary, including absolute quoted launch paths and
app-local dependency probes. They preserved the root RTC checkout, selected the nested Platform
app, and returned the expected install/launch commands. No dependencies were
installed in these apps and no app server, phone call or agent session was started.

**Live Platform lifecycle: not run.** `AGORA_APP_ID`, both REST customer variables,
`AGORA_CONVOAI_TOKEN`, and a test endpoint were unset. Mock HTTP validation is not
live integration evidence. No production resource was created or changed.

## 7. Outstanding issues and upstream dependencies

| Priority | Affected command/workflow | Expected behavior | Actual behavior | Recommended resolution |
| --- | --- | --- | --- | --- |
| **P0** | `convoai migrate` | Reuse engineering conversion, preserve originals and validate output, with dry run where supported | No supported utility/interface located; command reports unavailable and changes nothing | Engineering supplies repository, version and invocation/library contract. Integrate it with fixture-based legacy migration tests before GA. |
| **P0** | All authenticated lifecycle commands, especially session start/update/actions/stop | Verified lifecycle on approved GA test gateway/project | Only mocks/schema checks; no credentials or designated environment | Supply a disposable test project and approved test endpoint. Validate saved/ephemeral lifecycle, auth failures, redaction and cleanup; capture request IDs. Do not use production. |
| **P1** | `init` / `quickstart create --scenario platform` runtime | Upstream V3 apps run against the same GA contract | Upstream branches retain preview SDK pins/defaults; inspected SDKs use old stop routes/start types | SDK/quickstart owners update routes, 201/lowercase responses, pins and origin defaults; merge V3 layouts into default branches and run app acceptance. Continue explicit `--ref v3` before merge. |
| **P1** | `agent create/update --dry-run`, `convoai schema` | Schema and prose agree | Pipeline `{}` and nullable greeting prose conflict with schema; header still says realtime omitted | API/docs owners publish corrected, versioned specification. Until then omit default pipeline or use null, and do not rely on nullable greeting patches. Update snapshot/tests with approved resolution. |
| **P1** | npm install / release distribution | Release package contains runnable wrapper and publishing is enabled intentionally | Main lacks declared `bin/agora.js`; npm publishing is disabled | Land the existing npm work in PR #91, resolve integration conflicts, run its package install matrix and registry smoke checks before promoting the RC. Do not duplicate that implementation here. |
| **P1** | Cross-platform CLI execution | Windows/Linux runtime tests pass on final revision | macOS suite passed; six binaries compile, but other OS tests were not executed here | Run normal CI matrix on this branch before merge/release. |
| **P2** | Homebrew distribution | Supported tap/formula tracks RC/GA policy | Main has only a draft formula; separate PR #92 owns this work | Complete Homebrew PR acceptance and distribution handoff independently. |
| **P2** | Live logs/transcripts and MCP-only hosts | Optional streaming viewer and direct Platform MCP tools | Session state/request IDs and CLI commands are available; no new local webhook receiver or 35-tool MCP expansion | Add only after a supported event/retrieval contract and clear product requirement. |

## 8. Documentation and skills handoff

CLI-owned docs, examples, generated command help, automation/error references,
AGENTS.md and the in-binary Platform skill are updated. Cobra completions and
introspection automatically expose the new command and scenario trees. Existing
MCP quickstart/init discovery includes Platform and init's ref parameter.

External owners:

- **API/docs:** reconcile the source issues in `convoai/SOURCE.md`; publish the
  GA origins, 201 start response, lowercase status and colon actions. Add a stable
  version/date to the specification and a canonical migration utility link.
- **SDKs:** align Go/Python/TypeScript response types and session actions with the
  supplied contract. Confirm any SDK-only auth restrictions against that contract.
- **Quickstarts:** update SDK pins and endpoint defaults, retain the nested layout
  and server-only `AGORA_CUSTOMER_ID`/`AGORA_CUSTOMER_SECRET`, then merge V3 refs.
- **Agora skills/recipes:** teach the saved-agent/session distinction, file/stdin
  bodies, local dry-run limits and independent REST auth. Do not silently migrate
  existing RTC recipes or suggest copying credentials into frontend variables.
- **Release owners:** reconcile npm/Homebrew PRs, run OS CI and authenticated
  acceptance, and build with Go 1.26.12. No external messages were posted by this task.

## 9. Version and distribution recommendation

Recommend **0.3.0-rc.1**, followed by **0.3.0** only after acceptance gates clear.
This is a substantial additive surface over 0.2.13, so a minor release is clearer
than a patch. No version tags or package versions were stamped in the repository;
release automation continues to supply final versions.

GoReleaser's six OS/architecture targets match the npm platform manifests and
archive naming. The native release builds are checked separately from publishing.
A complete signed/SBOM/package publication pipeline was not run; GoReleaser,
cosign, package publishing and registry installation are not claimed as validated.

## 10. GA assessment

The in-repository implementation is ready for review and controlled RC testing.
It is **not GA-ready** until the P0 migration and live-acceptance gates are met.
Resolve the P1 SDK/quickstart, schema, npm and cross-platform checks before public
GA. The existing unrelated work in the original checkout was preserved.

## December 21 review follow-up

PR #101 and linked acceptance issues were reviewed for new feedback:

- Fixed session `list --status` validation: single and comma-separated values are
  validated as an array and sent as one comma-separated query parameter. Tests
  cover dry runs, wire serialization, and invalid/empty entries (#103).
- Documented GA-only endpoint compatibility, rejected the known incompatible
  Preview host before authentication or requests, and strengthened uncertain
  session-start recovery guidance. Tests assert that unexpected successful
  responses are not retried or exposed as raw payloads.
- A credential-free `curl --head --max-time 20 https://agents.api.agora.io`
  completed TLS verification and returned HTTP 404 at the root on December 21.
  This supersedes the December 18 TLS failure for this observation only; no
  authenticated lifecycle or telephony acceptance was performed.
- **P1, contract decision required (#105):** session duration limits differ
  between the pinned CLI contract (one hour) and the reviewed Docs candidate
  (72 hours). Pipeline nullability and clearing variable options/inbound routing
  also conflict across schemas or prose. Keep the pinned contract until the API
  owner approves a replacement; do not silently infer service behavior.
- **P1, external owners (#104, #110):** quickstart SDK pins and form field mappings,
  tutorial/package compatibility, and nested telephony duration units still need
  upstream acceptance. Preview test results do not substitute for GA validation.

Migration integration (#102) and authenticated GA lifecycle acceptance (#103)
remain P0 release gates. These changes do not certify GA readiness.

Subsequent engineering update: Fern PR #72 at
`e7084832ec8d4fd9a15b75254bed09f495abf95c` contains a newer candidate with session
history, 72-hour duration limits, and nullable update definitions. Its PR body
still describes the older 35-operation scope; inspect the file at the commit.
Docs PR #1761 is merged and #1762 carries further nullability alignment.
The CLI has not yet imported this newer candidate. Engineering indicated a CLI
specification update PR is in preparation; coordinate that change rather than
introducing competing contract edits. Issue #105 remains open until the CLI
pin, semantic validation, command discovery and regression tests are aligned.

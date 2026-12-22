# Conversational AI V3 release readiness

Reviewed December 17–21, 2026. Branch: `feat/convoai-v3-ga`, based on
`d620e5b` (v0.2.13 preparation). Current worktree: `/tmp/agora-cli-v3-sync`.

Implementation commits: `2bf94d4` (V3 API) and `e08d826` (Platform quickstarts).

## 1. Executive summary

The branch implements the 36 REST operations in the supplied V3 GA contract and
adds the nested Platform quickstart scenario for Go, Python and Next.js.
Existing CLI workflows remain available. The native binary remains standalone.

**Engineering source review and CLI acceptance completed.** The independent review found no confirmed release-blocking defect. Core lifecycle, PSTN controls/hang-up, browser audio and the extended live checks below passed. Global contract alignment (#105) is resolved. SDKs are published; the quickstart owner confirmed Go, Python and Next.js V3 on main with published pins, CI, CLI credentials, and live start/stop acceptance. Android main also pins the published Python beta at bbb28dc; device/live acceptance is not claimed. npm packaging from #91 is integrated and locally installation-tested. Migration remains a P2 follow-up (#102). Final hosted checks must pass on the merge revision; publishing and channel promotion remain explicit release operations.

No production resources were changed, no packages or tags were published, and
changes are on PR #101; no release was published.

## 2. Audit and implementation checklist

- [x] Read the CLI contributor instructions and the SDK/quickstart handoff.
- [x] Audit existing commands, BFF clients, project resolution, env handling,
      quickstart registry, MCP, JSON envelopes, tests and release workflows.
- [x] Review the public Platform reference, supplied engineering OpenAPI,
      SDK migration guide, and local Go/Python/TypeScript V3 worktrees.
- [x] Implement all 36 operations in the supplied specification.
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
- [x] Run core authenticated lifecycle, PSTN and browser audio acceptance in Testing.
- [x] Complete extended live acceptance in #103 within the documented no-dial campaign scope; see [evidence](convoai-v3-acceptance.md).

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

The current snapshot is the global-only SDK release contract at TypeScript commit
`046caf956451aa7908d32932df86a11bffdd4a4d`. Its paths and schemas match Fern #72
and all three SDK GA alignment branches. The SDK release branches now match its paths and schemas after their PR merges.
`internal/cli/convoai/SOURCE.md` records the source hash and comparison evidence.

Historical sources reviewed during the initial audit:

- [Published Platform reference](https://docs.agora.io/en/api-reference/api-ref/conversational-ai/platform)
- [Published OpenAPI source](https://github.com/AgoraIO/docs-portal/blob/main/content/openapi/conversational-ai/rest-api-platform.en.yaml)
- [Go SDK migration guide](https://github.com/AgoraIO/agora-agents-go/blob/3fb32432451f72a6e599e000afd351af19e35087/docs/guides/v3-preview.md)
- Local SDK release worktrees under `SDK_workspace/.worktrees/v3-dec21`:
  Go `3fb3243`, Python `4b9dc01`, TypeScript `780ccfc`.
- `SDK_workspace/CLI-platform-quickstarts.md` and each quickstart's `v3`
  `platform/README.md`, `platform/env.example`, and file inventory.

The supplied contract specifies the global GA origin, `/v1/projects`,
HTTP 201 session creation, lowercase session statuses, realtime pipelines, and
`:stop`, `:speak`, `:inject`, `:interrupt`. The initially inspected SDK
implementations retained older preview defaults and `/sessions/{id}/stop`; the
TypeScript session-start type initially had `STARTING | RUNNING`. The current SDK alignment branches now match the pinned Fern contract; the release branches now match as well.

## 3. Changes implemented and feature parity

All API rows below are **new GA functionality**: the existing CLI had no Engine
lifecycle client. “Implemented” means local code and mock/contract validation,
not live service certification.

| Capability | Existing CLI | V3 API | Updated CLI | Status |
| --- | --- | --- | --- | --- |
| Agent create/list/get/update/delete | None | 5 operations; saved UUID | `convoai agent` | Implemented |
| Saved and ephemeral session start | None | Separate `agent_session_id`; HTTP 201 | `session start`, `start-ephemeral` | Implemented |
| Session list/get/update/stop | None | Lowercase state, runtime replacement patches, colon stop | `convoai session` | Implemented |
| Live conversation history | None | Running-session conversation window | `session history` | Implemented; mocked validation, no persistence |
| Speech, message injection, interruption | None | Colon actions; dispatch receipts | `session speak/inject/interrupt` | Implemented |
| Secret sets and secret keys | None | 8 operations; write-only values | `convoai secret` including set-key/delete-key | Implemented |
| Phone number management | None | 5 operations; SIP/inbound policy | `convoai number` | Implemented |
| Campaign management | None | 8 operations including pause/resume/cancel | `convoai campaign` | Implemented |
| Cascaded/realtime provider configuration | External apps only | ASR/LLM/TTS/MLLM, credentials, tools/MCP | File/stdin request bodies validated against pinned schema | Implemented; provider/model access checked by service |
| Configuration validation | No Engine schema | OpenAPI shapes plus documented rules | Offline `--dry-run`, unknown/deprecated-field checks, saved secret references | Implemented; patch/state constraints remain server-side |
| REST authentication | Console OAuth only | Basic or ConvoAI token | Environment-only credentials; separate from Console login | Implemented |
| Concurrency/idempotency | No Engine behavior | ETags and session idempotency keys | Header flags; no automatic mutation retries | Implemented |
| Pagination | No Engine behavior | Cursor pages | One page per command, explicit `--cursor` | Implemented |
| Debugging | Project/install doctor | Session status/failure and request ID | Session retrieval, HTTP status/request IDs, safe errors | Implemented; PSTN controls and browser audio smoke passed |
| Webhook event schemas | Existing project webhook controls | Separate notifications contract; no receiver endpoint in this contract | Offline schema inspection; existing webhook controls preserved | Optional local receiver/viewer deferred |
| V3 Platform scaffolding | Root RTC apps only | Nested upstream apps | Go/Python/Next.js `--scenario platform`, `init --ref` | Implemented; Go/Python/Next.js main accepted by upstream owner |
| Existing RTC/Android/recipes | Supported | Separate application workflows | Defaults and layouts preserved | Existing behavior retained and tested |
| Legacy configuration migration | None | Engineering conversion utility | Clear unavailable error; converted files can be validated | P2 follow-up; awaiting engineering utility |
| AI coding-agent discovery | Introspection and MCP | N/A | New CLI tree, inherited flags, JSON and completions; Platform/ref through existing MCP tools | Implemented |
| Dedicated MCP tools for the 36 REST operations | None | N/A | CLI commands usable by agents | Optional follow-up |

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

Existing commands and exit-code contracts remain available. New global Conversational
AI scaffolds now select V3/main explicitly; `--engine-version 2` selects maintained
V2/v2. Existing apps are not upgraded. This new-scaffold default change requires
V3 on upstream main. Go/Python/Next.js readiness is confirmed; use explicit `--ref main`.
Additions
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
not runtime tests. The automated tests use local HTTP mocks and local Git fixtures. Hosted CI also
passed runtime tests on Linux, macOS and Windows at fa3814e; the live service
evidence is recorded separately below.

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
| `GOTOOLCHAIN=go1.26.12 /private/tmp/agora-v3-tools/govulncheck ./...` | Passed: 0 reachable vulnerabilities and 0 vulnerable imported packages; 4 findings only in unused module packages |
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
  --template <template> --scenario platform --ref main --template-only \
  --dir /private/tmp/agora-v3-smoke-final-<template> --json
```

All three passed on the final binary, including absolute quoted launch paths and
app-local dependency probes. They preserved the root RTC checkout, selected the nested Platform
app, and returned the expected install/launch commands. These clone-only checks installed no app dependencies and started no app servers
or sessions. Subsequent live tests are described below.

### Authenticated global-service acceptance (December 21)

Tested the CLI built from `fa3814e` against the designated Testing project, with
App ID verified through Console before mutations. These are real API requests.

- Both customer ID/secret Basic auth and App ID/certificate-derived token auth
  passed agent, session and number lists. The test helper used Agora's Go token
  builder v1.5.0; native token generation is not a CLI feature.
- Saved-agent create/get/conditional update/delete passed, including clearing
  greeting and verifying deletion. Saved and ephemeral RTC session start/get,
  speak/interrupt/stop passed and cleanup confirmed terminal states.
- PSTN testing created and removed temporary number registrations and a saved
  agent. Saved-agent update and live session update passed. The recipient confirmed
  audible speak, interruption, the updated phrase, and agent-controlled hang-up.
  The longer call ended around 100 seconds without CLI stop, below its call limit.
- Background Google Chrome joined RTC, published synthetic microphone input and
  received non-silent agent audio (maximum remote bitrate 32,160; level 0.763).
  No browser errors were reported. This was a minimal RTC harness, not full
  quickstart UI acceptance or proof of semantic speech recognition. Its aggregate
  received-byte counter stayed zero and is not used as evidence.
- Retention `none` correctly denied history reads with 403. A successful history
  read remains untested. Browser cleanup stop returned 409 after the session had
  ended; subsequent get confirmed a terminal state. Chrome and the harness closed.
- All test-created phone registrations and saved agents were deleted; sessions
  were verified terminal. No credentials or conversation recordings were attached.

Sanitized evidence and request IDs:
[core lifecycle](https://github.com/AgoraIO/cli/issues/103#issuecomment-7922125225),
[PSTN and browser](https://github.com/AgoraIO/cli/issues/103#issuecomment-7923081181).

Extended live acceptance is complete for filtered lists, inject with observable history, successful synthetic history, invalid and expired authentication, idempotency replay/conflict, stale ETags, write-only secret lifecycle, and future-scheduled campaign lifecycle. See [the detailed evidence and scope](convoai-v3-acceptance.md). No campaign dialing or positive running-campaign pause/resume was attempted; wire regressions cover those actions, and broader live telephony coverage remains follow-up work. All test-created resources were deleted or terminal.

## 7. Outstanding issues and upstream dependencies

| Priority | Affected command/workflow | Expected behavior | Actual behavior | Recommended resolution |
| --- | --- | --- | --- | --- |
| **P2** | `convoai migrate` | Reuse engineering conversion, preserve originals and validate output, with dry run where supported | No supported utility/interface located; command reports unavailable and changes nothing | Engineering supplies repository, version and invocation/library contract. Integrate it with fixture-based legacy migration tests after the V3 updates; not a release gate by itself. |
| Resolved | Extended live acceptance (#103) | Verify CLI operations and failure behavior | Extended live suite and cleanup passed | Evidence in convoai-v3-acceptance.md; no-dial campaign scope is explicit. |
| Resolved | Go/Python/Next.js quickstarts (#104) | Published SDK pins and accepted main branches | Owner confirms CI, CLI setup/credentials and live start/stop on main | Use explicit main; Android confirmation remains a separate follow-up. |
| Resolved | Global schema contract (#105) | Match approved GA schema | SDK release snapshot matches Fern routes/schemas; global-only metadata; regression tests pass | No further global contract decision required. Japan is deferred; service acceptance remains #103. |
| Integrated | npm distribution (#106) | Native package installation and upgrade work | PR #91 implementation integrated; local registry install/upgrade/npx tests passed | Hosted matrix verifies other targets. Enable publication and smoke-test the exact version before promoting latest. |
| CI | Cross-platform CLI execution | Checks pass on the revision to merge | All seven checks passed on 031c1fe | Documentation changes trigger fresh hosted checks; inspect their results before merge. |
| **P2** | Homebrew distribution | Supported tap/formula tracks RC/GA policy | Main has only a draft formula; separate PR #92 owns this work | Complete Homebrew PR acceptance and distribution handoff independently. |
| **P2** | Live logs/transcripts and MCP-only hosts | Optional streaming viewer and direct Platform MCP tools | Session state/request IDs and CLI commands are available; no new local webhook receiver or 36-tool MCP expansion | Add only after a supported event/retrieval contract and clear product requirement. |

## 8. Documentation and skills handoff

CLI-owned docs, examples, generated command help, automation/error references,
AGENTS.md and the in-binary Platform skill are updated. Cobra completions and
introspection automatically expose the new command and scenario trees. Existing
MCP quickstart/init discovery includes Platform and init's ref parameter.

External owners:

- **API/docs:** global contract discrepancies are resolved. Product owner reports
  public docs are live, with additional corrections in progress (#110). Link the
  remaining fixes and add the approved migration utility link when available.
- **SDKs:** merged, tagged and published; CLI-specific source review is complete.
- **Quickstarts:** Go/Python/Next.js main accepted with published SDK pins. Preserve server-only credentials; Android owner confirmation follows separately.
- **Agora skills/recipes:** teach the saved-agent/session distinction, file/stdin
  bodies, local dry-run limits and independent REST auth. Do not silently migrate
  existing RTC recipes or suggest copying credentials into frontend variables.
  These updates are in progress; skills are expected to land last per product owner.
- **Release owners:** reconcile npm/Homebrew PRs, run OS CI and authenticated
  acceptance, and build with Go 1.26.12. Evidence and handoffs are linked in GitHub issues.

## 9. Version and distribution recommendation

Recommend **0.3.0** once final revision checks pass. The CLI acceptance and engineering review are complete; use a release candidate only if additional upstream validation is desired.
This is a substantial additive surface over 0.2.13, so a minor release is clearer
than a patch. No version tags or package versions were stamped in the repository;
release automation continues to supply final versions.

GoReleaser's six OS/architecture targets match the npm platform manifests and
archive naming. The native release builds are checked separately from publishing.
A complete signed/SBOM/package publication pipeline was not run; GoReleaser,
cosign, package publishing and registry installation are not claimed as validated.

## 10. GA assessment

The CLI implementation, source review and documented live acceptance are complete. Merge after final hosted checks pass. Release operations still require package publication, exact-version installation smoke tests and deliberate channel promotion; no packages or tags were published by this work. Migration is deferred. Go/Python/Next.js quickstart readiness is confirmed; Android main has merged with the published Python beta; device acceptance remains an upstream follow-up. Unrelated work in the original checkout is preserved.

## December 21 contract alignment and release scope

- Pinned Fern #72 and verified schema/path equality with Go, Python and TypeScript
  `feat/v3-clause-ga-alignment` specs. After the SDK merges, `release/v3-platform` also matches all 36 operations,
  paths and schemas. The CLI now pins the SDK global-only server metadata. Japan is deferred
  to a separate branch and does not block the global release or require a Fern change.
- Added the 36th operation, `session history`, plus nullable update, duration,
  realtime turn detection, header and live-parameter regression coverage.
- Status filters and GA-only endpoint/retry guidance from reviewer feedback remain.
- All seven hosted checks passed on 031c1fe, including macOS. Documentation-only
  updates still require checking their own hosted results before merge.
- Authenticated global-service lifecycle, PSTN controls/hang-up and browser audio
  passed. Extended acceptance is recorded in section 6 and convoai-v3-acceptance.md.
- Migration integration is now P2 (#102), after the V3 updates. If direct API
  management retains unresolved release blockers, revisit shipping that surface
  separately from onboarding/quickstart updates. Do not waive live acceptance.

## Dual-version onboarding update

The CLI now has per-command/environment engine selection, a remembered global
new-app preference, regional compatibility guards, local `.agora/engine.json` metadata, and JSON
recovery guidance. First eligible interactive global init defaults to V3; later
runs use the remembered selection. Existing unversioned apps are not inferred
from SDK versions or migrated. Platform/direct API commands require global V3.
Recipes support optional catalog-declared engine versions, refs and per-version
env/setup metadata. Legacy recipes retain their no-selector workflow. Production
catalog adoption requires per-recipe owner verification; see #114. CLI help and automation guidance document these boundaries.

This changes the default branch for new global Conversational AI scaffolds to
main (V3), with v2 as the maintained legacy branch. Upstream main must be updated
before releasing these defaults. Engineering must verify V2 branch SDK pins and
CN runtime/provider support; the CLI selector itself does not establish those
upstream capabilities. See [skills handoff](handoffs/v2-v3-skills.md) and
[quickstart handoff](handoffs/v2-v3-quickstarts.md).

Earlier live acceptance applies to fa3814e. New selector tests use local fixtures;
rerun acceptance impacted by any future API changes rather than claiming the old
live evidence covers a changed API implementation.

Dual-version local validation passed with Go 1.26.12: `go test -count=1 ./...`,
`PATH=/private/tmp/agora-v3-tools:$PATH LINT_GO_STRICT=1 make lint`,
`go vet ./...`, and `make build`. These selector tests use local fixtures, not
new live service calls. Check hosted CI for this revision before merge.

### Quickstart-owner review corrections

The proposed automatic CN-to-v2 fallback was not a validated runtime path: Go,
Python and Next.js v2 used Area.US and global providers; Android defaulted to
NORTH_AMERICA. CLI Conversational AI setup now stops in that context pending an
owner-approved regional configuration. No routing guarantee is inferred from a
branch name. Public version guidance uses v2/v3; technical guardrails remain.

Existing released CLIs clone the default branch, so publishing an update after
the main switch does not protect clients that do not upgrade. The agreed transition temporarily makes `v2` the default branch in each
quickstart repository. New CLI builds explicitly select main/v2. Returning the
default to main requires a readiness review, not an automatic two-week timer. Python v3 is reported
as 3.0.0b1 / v3.0.0-beta.1, a prerelease, while Go/TypeScript are stable 3.0.0;
Python stability claims and acceptance must reflect that distinction. All
quickstarts should ignore `/.agora/` and their credential env files.

### Confirmed release policy and coordination owner

Product has approved launching Python v3 with `agora-agents==3.0.0b1`
(tag `v3.0.0-beta.1`) as an explicitly disclosed prerelease. A stable Python
3.0.0 release is not a prerequisite solely because this package is beta; normal
publication, compatibility and acceptance checks still apply. Correct any setup
instruction that substitutes `agora-agents==3.0.0` before that release exists.

@littledogwang is the CLI coordination owner for CN verification and will work
with the regional quickstart/docs owners. Keep the regional setup block until
endpoint/provider configuration and CLI setup are verified. The owner must also
provide an approved support/setup URL for the actionable CLI error. That URL is
still outstanding; do not invent one or recommend bypassing the guard.

# Changelog

All notable changes to Agora CLI are documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

When tagging a new release, rename the `[Unreleased]` section to the new version
(e.g. `[0.2.0] - 2026-05-05`), add a fresh empty `[Unreleased]` heading at the top,
and update the link references at the bottom of this file.

When adding a new entry, link the change to the PR or commit that introduced it
using the trailing `([#123](https://github.com/AgoraIO/cli/pull/123))` convention.
Earlier entries pre-date this convention and only carry their version's compare link.

## [Unreleased]

- Support native npm installation and in-place global npm upgrades. ([#91](https://github.com/AgoraIO/cli/pull/91))

### Fixed

- Resolve the legacy quickstart `--ref v3` alias to `main` and record the resolved ref in local metadata. ([#101](https://github.com/AgoraIO/cli/pull/101))
- Let v3-only Platform quickstarts and direct API commands ignore a saved onboarding v2 preference while rejecting explicit v2 selections. Direct API commands also preserve recorded v2 workspace guards. ([#101](https://github.com/AgoraIO/cli/pull/101))
- Preserve `setup-required` and regional capability details in `init` output when a quickstart needs additional configuration. ([#101](https://github.com/AgoraIO/cli/pull/101))
- Clarify errors for operations unavailable in the selected Console region. ([#101](https://github.com/AgoraIO/cli/pull/101))

- Update V3 API compatibility: 72-hour limits, nullable patches, realtime settings, and session history. Remove the obsolete session-list `--order` flag. Migration tooling is deferred to a follow-up. ([#101](https://github.com/AgoraIO/cli/pull/101))

- Validate single and comma-separated session status filters as arrays; clarify GA-only endpoints, reject the incompatible Preview host before requests, and document safe recovery after uncertain session starts. ([#101](https://github.com/AgoraIO/cli/pull/101))

### Added

- Include the resolved v2/v3 engine selection in existing init telemetry when available, respecting capture modes and opt-outs. This measures setup selection, not live conversation usage. ([#101](https://github.com/AgoraIO/cli/pull/101))

- Support v2/v3 recipes through explicit catalog `cli.engineVersions` mappings, with CLI/MCP engine selection, per-version env/setup metadata and local engine records. Each version uses its declared ref: for example, v2 → `v2` and v3 → `main`, or v2 → `main` for a v2-only recipe. A missing version branch never triggers an automatic fallback to `main`; undeclared versions and conflicting refs fail before setup. Legacy recipes without mappings keep their existing no-selector behavior. ([#101](https://github.com/AgoraIO/cli/pull/101))

- Add V2/V3 quickstart selection with `--engine-version`, `AGORA_ENGINE_VERSION`, remembered global defaults, regional compatibility guards, local app metadata and machine-readable recovery guidance. V3 uses main and maintained V2 uses v2; existing apps are not migrated. ([#101](https://github.com/AgoraIO/cli/pull/101))

- Add `agora convoai` with the 36 operations in the V3 Platform API contract: agent, session, secret, number and campaign management, including realtime pipelines and session speech actions. Add local schema validation, dry runs, stdin input, conditional writes and structured errors.
- Add the nested `platform` quickstart scenario for Go, Python and Next.js, server-only REST credentials, and `init --ref`. Existing voice-agent scenarios, RTC layouts, Android and recipes remain supported.
- Add V3 examples, migration guidance and an offline OpenAPI schema command. `convoai migrate` reports that migration is not yet available and leaves existing files unchanged.

### Compatibility

- New global Conversational AI scaffolds select v3/main; use `--engine-version 2` for maintained v2. Other supported Console regions default to v2 where v3 is unavailable. Setup and env writes align runtime area and report required LLM/TTS credentials only when supported by the cloned env example. Older examples retain their existing env contract. Existing apps are not relabeled and SDK versions are unchanged; provider key values are never written by the CLI. Platform and direct API management require v3.

- These are additive CLI commands. V3 application migration separates persistent `agent_id` from `agent_session_id`, uses the GA `/v1/projects` routes, lowercase session statuses, HTTP 201 session creation and colon session actions. Do not use the old preview SDK response/routing assumptions with these commands.
- During rollout, quickstart repositories currently keep `v2` as their GitHub default for older CLIs. This CLI selects `main`/`v2` explicitly; use `--engine-version 3` for v3 and `--engine-version 2` for maintained v2. Python v3 launches as the explicitly disclosed `3.0.0b1` beta. ([#101](https://github.com/AgoraIO/cli/pull/101))


## [0.2.13] - 2026-12-14

### Added

- Add `--source <source>` to `agora login` and `agora auth login`. The CLI passes any non-empty value as `utm_source` and includes the campaign parameters in the SSO authorization URL ([#94](https://github.com/AgoraIO/cli/pull/94)).

### Changed

- Record `init` attempts before validation and catalog lookup in the CLI and MCP. In full telemetry mode, save the operation ID in `.agora/project.json` to link demo usage to the originating `init` command ([#90](https://github.com/AgoraIO/cli/pull/90)).
- Update the Go toolchain to 1.26.12 ([#95](https://github.com/AgoraIO/cli/pull/95)).

### Fixed

- Let the OAuth callback finish sending the login result to the browser before shutting down the local server ([#94](https://github.com/AgoraIO/cli/pull/94)).
- Use the built-in Windows `tar.exe` to extract `agora.exe` when `unzip` is unavailable in Git Bash, MSYS2, or Cygwin ([#97](https://github.com/AgoraIO/cli/pull/97)).
- Fix the README link to the Markdown documentation mirror ([#93](https://github.com/AgoraIO/cli/pull/93)).

## [0.2.12] - 2026-12-02

### Changed

- Remove Agora App IDs from CLI usage telemetry in every capture mode ([#88](https://github.com/AgoraIO/cli/pull/88)).
- Update `github.com/spf13/pflag` to 1.1.0, `golang.org/x/term` to 0.48.0, and `golang.org/x/sys` to 0.50.0, and the release workflow's `sigstore/cosign-installer` to 4.1.4 and `anchore/sbom-action` to 0.24.4 ([#74](https://github.com/AgoraIO/cli/pull/74), [#77](https://github.com/AgoraIO/cli/pull/77), [#84](https://github.com/AgoraIO/cli/pull/84), [#85](https://github.com/AgoraIO/cli/pull/85), [#86](https://github.com/AgoraIO/cli/pull/86)).

## [0.2.11] - 2026-11-29

Global usage telemetry is enabled by default in official release builds. Telemetry defaults to off in the other Console region. Use `agora telemetry disable` to opt out. In this release, some Global project and init events can include Agora App IDs. See the [telemetry documentation](https://agoraio.github.io/cli/telemetry.html) ([#81](https://github.com/AgoraIO/cli/pull/81)).

### Added

- Report `savedPreference`, `transportConfigured`, and `captureActive` in telemetry status output. `enabled` continues to reflect runtime opt-outs ([#76](https://github.com/AgoraIO/cli/pull/76)).
- Add per-region usage capture modes (`off`, `aggregate`, `full`). Global keeps `full`. The other Console region defaults to `off`, uses only its own collector (`AGORA_TELEMETRY_CN_URL`, `AGORA_TELEMETRY_CN_MODE`), and never falls back to the global collector. Telemetry status now reports `region` and `captureMode`, and `captureActive` is false whenever the effective mode is `off`. Capture is also off when the local CLI context cannot be read ([#82](https://github.com/AgoraIO/cli/pull/82)).

### Changed

- Rename the `project show --json` token debug status to `signalingTokenDebugEnabled` and remove the misleading token capability warning from `project doctor`. Update consumers of the old `tokenEnabled` result field.

### Fixed

- Update the Go toolchain to 1.26.11 ([#80](https://github.com/AgoraIO/cli/pull/80)).

## [0.2.10] - 2026-09-20

RTC video-call onboarding and package-manager compatibility.

### Added

- Add RTC video-call onboarding to `agora init` and `agora quickstart`, with scenario selection, RTC-only project defaults, workspace readiness checks, and native npm setup commands when the required pnpm version is unavailable ([#69](https://github.com/AgoraIO/cli/pull/69)).

## [0.2.9] - 2026-08-24

Quickstart project and environment consistency, Android onboarding, Windows installer compatibility, and release workflow maintenance.

### Added

- Add the Android conversational AI client/server quickstart to `agora init` and `agora quickstart`, writing credentials only to the included Python server and returning setup steps for the server, HTTPS tunnel, and Android client ([#55](https://github.com/AgoraIO/cli/pull/55)).
- Add official recipe discovery with `agora recipes list/show` and recipe-backed initialization with `agora init --recipe <slug>`. Recipe metadata is resolved from the versioned `recipes.agora.io` API before project creation, and the API-provided env contract drives credential writing without framework guessing.

### Changed

- Expand installation guidance with the canonical Agora CDN, GitHub-hosted fallbacks, the S3 mirror option, and a PowerShell 7 guard with an actionable process-scoped execution-policy workaround ([03f46af](https://github.com/AgoraIO/cli/commit/03f46af), [#61](https://github.com/AgoraIO/cli/pull/61)).
- Update GitHub Actions dependencies to `actions/setup-node@v7` and `actions/setup-go@v7` ([#57](https://github.com/AgoraIO/cli/pull/57), [#58](https://github.com/AgoraIO/cli/pull/58)).
- Align the Python quickstart `nextSteps` install command with the upstream template (`bun run setup` instead of `bun install`) ([#60](https://github.com/AgoraIO/cli/pull/60)).
- Make clone-only quickstart creation explicit with `--template-only`; interactive runs prompt for an existing project when none resolves, while JSON, CI, and non-TTY runs fail before cloning with `QUICKSTART_PROJECT_REQUIRED` ([91cb8f7](https://github.com/AgoraIO/cli/commit/91cb8f7)).

### Fixed

- Bump the pinned Go toolchain to 1.26.6 to address reachable standard-library vulnerabilities reported by `govulncheck` in Go 1.26.5 ([09fcba8](https://github.com/AgoraIO/cli/commit/09fcba8)).
- Ensure `agora init`, `quickstart env write`, and `project env write` share credential-file semantics: Python and Go use `server/.env` with `AGORA_APP_ID` and `AGORA_APP_CERTIFICATE`, template example values are preserved, and unsupported legacy credential names are normalized consistently; align with the upstream Python and Go env-file migrations ([91cb8f7](https://github.com/AgoraIO/cli/commit/91cb8f7), [b285093](https://github.com/AgoraIO/cli/commit/b285093), [Python #26](https://github.com/AgoraIO-Conversational-AI/agent-quickstart-python/pull/26), [Go #8](https://github.com/AgoraIO-Conversational-AI/agent-quickstart-go/pull/8)).

### Documentation

- Add `docs/env-local.md` explaining that Quickstart env files are created by the CLI from the template example plus the selected project's App ID and App Certificate (not downloaded from Console); link it from `README.md`, `docs/llms.txt`, and `docs/sitemap.xml` ([#59](https://github.com/AgoraIO/cli/pull/59)).
- Clarify the README Quick Start around `agora init` project selection (including `Default Project` reuse vs interactive picker), `--project` / `--new-project`, `.agora/project.json` vs `project use`, and that env files are written by the CLI rather than downloaded from Console ([#60](https://github.com/AgoraIO/cli/pull/60)).

## [0.2.8] - 2026-07-28

Region-aware authentication, OAuth UX, quickstart compatibility, and installer and documentation delivery improvements.

### Added

- Render branded, region-aware OAuth callback pages and keep the browser response open until token exchange and session persistence complete; reject duplicate callbacks ([#52](https://github.com/AgoraIO/cli/pull/52)).
- Add installer synchronization on pushes to `main`, keeping the canonical `dl.agora.io` installer scripts current between tagged releases ([#46](https://github.com/AgoraIO/cli/pull/46)).

### Changed

- Add region-aware CLI profile support for `global` and `cn`: `agora login --region` now selects API/OAuth endpoints, Console/docs links, quickstart URLs, doctor network checks, and the project context region used by later commands ([#40](https://github.com/AgoraIO/cli/pull/40)).
- **BREAKING**: `agora login` without `--region` now resets the active region to `global` and clears session-scoped project context and the project-list cache. Pass `--region cn` to authenticate against the cn control plane ([#40](https://github.com/AgoraIO/cli/pull/40)).
- **BREAKING**: Remove `--region` from `agora init` and `agora project create`; new projects now use the active login region instead of a per-command region flag ([#40](https://github.com/AgoraIO/cli/pull/40)).
- **BREAKING**: Update public JSON shapes for region-aware profiles: `auth login --json` and `auth status --json` include `data.region`, while project list/show API models no longer expose a project `region` field because the project APIs do not return it ([#40](https://github.com/AgoraIO/cli/pull/40)).
- **BREAKING**: Stop persisting CLI API/OAuth integration values in `config.json`. `apiBaseUrl`, `oauthBaseUrl`, `oauthClientId`, and `oauthScope` are now derived from the selected login region or explicit environment variable overrides. Existing configs auto-migrate to schema version `4` and drop those legacy keys on first load; users who previously pinned custom endpoints in `config.json` should move those values to environment variables ([#40](https://github.com/AgoraIO/cli/pull/40)).
- Add `PROJECT_REGION_MISMATCH` when a repo-local `.agora/project.json` binding points to a different region than the active login region ([#40](https://github.com/AgoraIO/cli/pull/40)).
- Align Python and Go quickstart environment wiring with the upstream repositories, targeting `server/.env.local` and the correct `AGORA_APP_ID` / `AGORA_APP_CERTIFICATE` keys while preserving compatibility with legacy layouts ([#53](https://github.com/AgoraIO/cli/pull/53)).
- Make `dl.agora.io` the canonical installer URL, with GitHub Pages/raw GitHub retained as documented alternatives ([#46](https://github.com/AgoraIO/cli/pull/46)).
- Move internal documentation out of the public Pages source and make Pages artifact preparation safer and deterministic, including a check that generated artifacts contain no executable files ([#48](https://github.com/AgoraIO/cli/pull/48), [#49](https://github.com/AgoraIO/cli/pull/49)).
- Update GitHub Actions dependencies and Go modules, including Go 1.26.5 and `golang.org/x/term` 0.45.0, and migrate the lint configuration and CI workflow to golangci-lint v2 ([#42](https://github.com/AgoraIO/cli/pull/42), [#47](https://github.com/AgoraIO/cli/pull/47), [#56](https://github.com/AgoraIO/cli/pull/56)).
- Correct the documented `AGORA_LOGIN_TIMEOUT_MS` default to `120000` milliseconds to match the implementation.

### Fixed

- Avoid detecting Go quickstarts as Python quickstarts when resolving environment layouts, and preserve existing env files and legacy credential keys during quickstart env writes ([#53](https://github.com/AgoraIO/cli/pull/53)).
- Correct the Go skills and README quickstart wording from a token-service recipe to the actual Go ConvoAI voice-agent quickstart ([#53](https://github.com/AgoraIO/cli/pull/53)).

## [0.2.7] - 2026-06-29

Installer fallback and release workflow safeguards.

### Added

- Add S3-backed fallback downloads for `install.sh` and `install.ps1`, controlled by `AGORA_INSTALL_SOURCE`, with checksum verification and end-to-end fallback coverage ([#44](https://github.com/AgoraIO/cli/pull/44)).

### Changed

- Disable npm publishing until the required release credentials are available and skip the apt repository job when its GPG key is not configured ([#45](https://github.com/AgoraIO/cli/pull/45)).
- Make installer fallback errors identify the sources actually attempted and harden Unix installer smoke tests against fixture-server timing and port conflicts.

## [0.2.6] - 2026-06-29

Project webhooks.

### Added

- Add `agora project webhook` commands for creating, listing, inspecting, updating, and deleting project webhooks, including event selection and validation.
- Expose project webhook operations through the MCP server and document the webhook API, event fields, safe response fields, and delivery-region behavior ([#43](https://github.com/AgoraIO/cli/pull/43)).

### Changed

- Keep the public documentation site focused on supported user-facing docs and document webhook event, secret, and delivery-region behavior.

## [0.2.5] - 2026-06-05

Installer migration, quickstart scaffold cleanup, and onboarding doc refresh.

### Added

- Add `install.sh --replace-npm` to migrate from a global npm-managed `agoraio-cli` install to the standalone installer by running `npm uninstall -g agoraio-cli` before installing the binary.
- Emit a `clone:strip-git` progress event after removing upstream template git metadata during quickstart scaffolds.

### Changed

- Remove upstream `.git` metadata after quickstart scaffolds are cloned so demos start without the template repository's history.
- Improve managed-install errors with explicit uninstall-and-reinstall guidance so users can switch to the standalone installer without relying on side-by-side PATH shadowing.
- Update website install and troubleshooting docs with npm-to-standalone migration steps and clearer PATH shadowing guidance.
- Restructure README quick start, command routing tables, env workflows, and documentation index.
- Document CI and release workflow expectations in CONTRIBUTING.md.

### Fixed

- Bump the pinned Go toolchain to 1.26.4 so release builds include stdlib fixes for GO-2026-5037 and GO-2026-5039.

## [0.2.4] - 2026-06-01

npm release workflow trigger tag for the v0.2.3 Cosign bundle signing fix.

### Changed

- Split npm release authentication: `agoraio-cli` continues to use npm trusted publishing with provenance, while the six native platform packages publish with `NPM_TOKEN`.

## [0.2.3] - 2026-06-01

Release signing fix.

### Fixed

- Update GoReleaser Cosign signing to emit `checksums.txt.sigstore.json` with `--bundle`, matching Cosign's current bundle-based signing flow.

## [0.2.2] - 2026-05-26

Python quickstart repository URL correction.

### Fixed

- Point the Python conversational AI quickstart clone URLs at `AgoraIO-Conversational-AI/agent-quickstart-python` instead of the retired `AgoraIO-Community` repository.

## [0.2.1] - 2026-05-20

Automation hardening, quickstart reliability fixes, agent introspection and MCP progress improvements, and release-artifact rename.

### Added

- Emit a `clone:override` progress event when `AGORA_QUICKSTART_<TEMPLATE>_REPO_URL` overrides the clone URL, so workshop and CI runs can confirm which fork they cloned.
- Document `AGORA_QUICKSTART_<TEMPLATE>_REPO_URL` in `agora env-help` and the automation reference.
- Add MCP `notifications/progress` forwarding for long-running tools when clients pass `_meta.progressToken`.
- Add `headlessSafe` and `interactivity` metadata to `agora introspect --json` command records.
- Add automation contract tests for representative `docs/automation.md` examples.

### Changed

- `agora open` now defaults to URL-only behavior in CI and non-TTY sessions (unless `--browser` is explicitly passed), and adds explicit `--browser` / `--no-browser` conflict validation.
- `agora init` now requires `--template` in non-interactive (`--yes`) runs instead of silently selecting the first available template; init JSON output now includes `projectSelectionReason` for deterministic agent branching.
- Block installer-managed `agora upgrade` in CI unless `AGORA_ALLOW_UPGRADE_IN_CI=1` is set; blocked runs return `status: "manual"` with `ciBlocked: true` and suggest `agora upgrade --check --json`.
- Align `go.mod` module path with the public repository: `github.com/AgoraIO/cli` (replaces the workspace-only `github.com/agora/cli-workspace/agora-cli-go` path).
- Rename GitHub release archives from `agora-cli-go_v*` to `agora-cli_v*` starting in v0.2.1 (install scripts and docs use the new name). `agora upgrade` selects the archive prefix from the target release version: `agora-cli-go_*` for v0.1.7–v0.2.0, `agora-cli_*` for v0.2.1+.

### Fixed

- Disable git credential helpers for quickstart clone subprocesses so `agora init` and `agora quickstart create` succeed in non-interactive agent and CI environments without macOS keychain access.
- Pass `--` before the repo URL and target directory on `git clone` so values starting with `-` cannot be parsed as git options.
- Fail fast with `QUICKSTART_GIT_MISSING` when `git` is not on `PATH`, with `QUICKSTART_REF_INVALID` for malformed `--ref` values, and with `QUICKSTART_REPO_OVERRIDE_INVALID` when the env override URL is malformed, instead of surfacing cryptic git errors.

### Upgrade notes

**Direct installer (`install.sh` / `install.ps1`):** Fresh installs and re-runs of the installer fetch the correct archive name automatically. If you are on v0.1.7 through v0.2.0 and `agora upgrade` fails to download v0.2.1+, re-run the installer once:

```bash
curl -fsSL https://raw.githubusercontent.com/AgoraIO/cli/main/install.sh | sh
```

Those older binaries only know the `agora-cli-go_*` archive prefix; after one reinstall, future upgrades use `agora-cli_*`.

**npm / package managers:** Use your package manager as usual (`npm update -g agoraio-cli`, etc.). Archive naming does not affect npm installs.

**Automation scripts:**

| Before | After |
| ------ | ----- |
| `agora init demo --yes` (silent template pick) | `agora init demo --template nextjs --yes` (required) |
| `agora upgrade` in CI jobs | `agora upgrade --check --json` (non-mutating) |
| `agora open --target docs` in CI | URL-only by default; pass `--browser` to force launch |

Set `AGORA_ALLOW_UPGRADE_IN_CI=1` only when a CI job intentionally needs to mutate the installed binary.

### Documentation

- Align `AGENTS.md` with shipped `project doctor --deep` behavior and document current `agora open` browser-launch rules.
- Expand `docs/automation.md` and `docs/llms.txt` with MCP transport/auth caveats, headless CI guidance, init/upgrade automation fields, and `agora env-help` discovery pointers.
- Update agent quickstart rule and skills examples to include deterministic init (`--new-project`) defaults.
- Document MCP progress notifications (`_meta.progressToken`) in `docs/automation.md`, `docs/llms.txt`, `agora mcp serve` help, and the skills catalog.
- Document envelope versioning policy, login NDJSON parsing, raw `project env` hints, and boolean config flag syntax (`--flag=false`) in automation and troubleshooting docs.
- Surface enterprise install paths for locked-down environments in `README.md` and `docs/install.md`.
- Fix contributor clone path in `CONTRIBUTING.md` to match the canonical `git clone … && cd cli/` layout.
- Align npm package `repository.directory` paths with the repo root layout and update the issue template docs link.
- Document archive naming and upgrade migration in `docs/install.md` and `docs/troubleshooting.md`.
- Add a GitHub Pages skip link for keyboard navigation.

## [0.2.0] - 2026-05-05

### Added

- Add GitHub Pages publishing for generated CLI docs and route `agora open --target docs` to the human CLI docs site, `agora open --target docs-md` to the agent-facing raw Markdown docs under `/md/`, and `product-docs` to Agora product docs.
- Add `internal-docs/pages/site.env` and Pages build-time URL injection so staging docs can publish with different `CLI_DOCS_BASE_URL` / `CLI_DOCS_MD_BASE_URL` values while keeping predictable human and Markdown paths.
- Add a custom GitHub Pages theme for the human docs with responsive layout, system light/dark mode via `prefers-color-scheme`, and no manual theme toggle.
- Add `make docs-preview` for a Ruby/Jekyll local docs preview that builds with localhost-friendly paths, injects localhost docs URLs, and serves both the human site and `/md/` Markdown tree.
- Add global `--yes` / `-y` and `AGORA_NO_INPUT=1` support to accept defaults and suppress prompts.
- Add pretty-mode progress status lines for long-running clone, OAuth, and project creation work.
- Add dynamic shell completions for project names, quickstart templates, and project features, with an on-disk completion cache under `<AGORA_HOME>/cache/projects.json` so `agora project use <TAB>` is instant on warm caches. Configurable via `AGORA_PROJECT_CACHE_TTL_SECONDS` and disable-able via `AGORA_DISABLE_CACHE=1`.
- Add `agora mcp serve` so MCP-capable agents can use local Agora CLI tools, exposing the full surface (`agora.version`, `agora.introspect`, `agora.auth.*`, `agora.config.*`, `agora.telemetry.status`, `agora.upgrade.check`, `agora.project.*` including `create`/`env`/`feature.{list,status,enable}`, `agora.quickstart.*`, and `agora.init`).
- Add drop-in agent rule snippets under `docs/agents/` and `agora init --add-agent-rules` with safe append-when-exists semantics: subsequent runs update only the Agora-managed block between sentinel markers and never destroy pre-existing user content.
- Add `install.sh --uninstall` and `install.ps1 -Uninstall`.
- Add CODEOWNERS, Dependabot, and a scheduled `govulncheck` workflow.
- Add `PROJECT_NAME_REQUIRED` error code for `project create` and the equivalent MCP tool.
- Add `agora project list --refresh-cache` to explicitly refresh the unfiltered first page used by project-name shell completion.
- Infer coarse agent labels for API `User-Agent` when `AGORA_AGENT` is unset; explicit `AGORA_AGENT` still takes precedence.
- Add top-level `agora doctor` command for an install self-test (binary path, PATH resolution, version, AGORA_HOME writability, API/OAuth network reachability, auth state, MCP host detection). Distinct from `agora project doctor` which validates a remote project.
- Add `agora env-help` command listing every `AGORA_*` (and `DO_NOT_TRACK`, `NO_COLOR`) environment variable the CLI honors, grouped by category, with defaults and accepted values. JSON envelope returns the catalog plus a category index.
- Add `agora skills` (list / show / search) curated workflow recipes for humans and AI agents. Read-only catalog shipped in the binary today; future releases can move to fetched skills with the same JSON shape.
- Add `--debug` global flag as the canonical name for runtime log echo (mirrors `AGORA_DEBUG=1`). Matches `gh`, `vercel`, `stripe`, and `supabase` conventions. See **Removed** below for the legacy `--verbose` / `AGORA_VERBOSE` cleanup that landed alongside it.
- Add `agora self-update` as an alias for `agora upgrade` / `agora update`.
- Add `--format envelope|json` to `agora project env` so callers can be explicit about the unified JSON envelope shape; `--format dotenv|shell` continue to render raw stdout for shell sourcing. Unknown formats now produce a typed error listing the valid choices.
- Add Cobra typo suggestions (`SuggestionsMinimumDistance: 2`) so `agora projct doctor` prints "Did you mean this? project". Matches `gh`, `kubectl`, `git` UX.
- Add `SECURITY.md` (private disclosure process, supported versions, safe harbor) and `SUPPORT.md` (channel routing for questions, bugs, security, install issues).
- Add `docs/troubleshooting.md` and link it from the README; add `Troubleshooting` and `Telemetry` to the GitHub Pages nav and sitemap.
- Add `docs/schema/envelope.v1.json` — JSON Schema for the unified envelope so wrappers can generate types or validate at runtime.
- Add curated agent rule snippets for the new `doctor`, `env-help`, and `skills` surfaces in the existing `docs/agents/` rule files via the next sync.
- Make installer shell setup auto-on by default and add granular opt-out flags. `install.sh` now adds the install directory to your shell rc when `agora` isn't already on `PATH` and writes a tab-completion script for the detected shell (bash, zsh, fish); `install.ps1` mirrors the behavior for user PATH and a PowerShell `$PROFILE` completion loader. New flags: `--no-path` / `-NoPath` (skip PATH only), `--no-completion` / `-NoCompletion` (skip completion only), and the umbrella `--skip-shell` / `-SkipShell` (binary only, no shell modifications). Matches modern installer DX (bun, fnm, deno, uv, volta). Auto-PATH wiring is **best-effort**: when the user's shell rc is unwritable (root-owned `~/.zshrc`, read-only mount, UAC denial, etc.) the installer never aborts — it uses bun-style branch wording (`<file> is not writable, so the installer can't add agora to your PATH automatically.`) followed by an indented action block that names the installed binary path and the exact `export PATH=...` (POSIX) or `setx PATH ...` (Windows) line to paste. The same block is reused when the user explicitly opts out via `--no-path`, so the message is identical across both paths.
- Polish installer DX to match bun / uv conventions: softer wording when the shell rc is unwritable (no implicit-failure tone), an `exec $SHELL` (POSIX) / `$env:Path += ';...'` (PowerShell) follow-up so the user can use `agora` in the current shell after install, a bash candidate-list walk that chooses the first writable rc among `~/.bashrc`, `~/.bash_profile`, and `~/.profile`, and a docs URL footer in the manual fallback block. Backed by a new shell-based smoke test (`scripts/test-installer-messages.sh`) wired into CI to prevent regression.
- `agora doctor` now suggests the exact shell-aware command for fixing a missing PATH entry. The `path_resolution` failure suggestion now reads `echo 'export PATH="<dir>:$PATH"' >> ~/.zshrc && source ~/.zshrc` for zsh, the equivalent for bash and `fish_add_path` for fish, the `setx PATH ...` form on Windows, and a generic `~/.profile` fallback for unknown shells. The doctor derives `<dir>` from the running binary's location, so the command is always copy-pasteable.
- Add a curated `Requirements` and `Verifying release artifacts` section to the README, plus links to `SECURITY.md`, `SUPPORT.md`, the new troubleshooting doc, and `docs/schema/envelope.v1.json` from the Docs index.
- Add a telemetry stub (`internal/cli/telemetry.go`) with the `telemetryClient` interface, default no-op sink, redaction helper, and `sentryClient` placeholder so the next release wires Sentry by adding the SDK + replacing one constant. The on/off contract (`agora telemetry`, `AGORA_SENTRY_ENABLED`, `DO_NOT_TRACK`) is fully wired; transport is a no-op until Sentry is connected.
- Add the proposal documents `internal-docs/proposals/supply-chain-hardening.md`, `internal-docs/proposals/ci-matrix-expansion.md`, and `internal-docs/proposals/telemetry-sentry-wireup.md` for the next release.

### Changed

- Switch npm platform package wiring from scoped `@agoraio/cli-*` packages to unscoped `agoraio-cli-*` packages.
- Standardize README command examples on the installed `agora` command.
- Standardize contributor contact email on `devrel@agora.io`.
- Consolidate the `rtc` / `rtm` / `convoai` feature list into a single source of truth (`internal/cli/features.go`); `init`, `project create`, `project doctor`, `project feature {list,status,enable}`, MCP tools, shell completion, and `--help` text all read from the same catalog so future feature additions only need one entry.
- Default newly created projects to enable `rtc`, `rtm`, and `convoai`, make `convoai` imply `rtm` during project creation, and add `--rtm-data-center` for `init` / `project create` when RTM should be configured for a specific data center.
- Refine `agora init` project selection so `--project` binds explicitly, `--new-project` creates explicitly, `"Default Project"` auto-selects by exact name, and interactive sessions without a default show existing projects plus a create-new option.
- `agora project env write` detects Next.js workspaces and writes `NEXT_PUBLIC_AGORA_APP_ID` / `NEXT_AGORA_APP_CERTIFICATE`, with `--template nextjs|standard` to override auto-detection.
- `project env write` now creates or updates repo-local `.agora/project.json` for the selected project, recording `projectType` (framework/language detection such as `nextjs`, `go`, `python`, `node`, `standard`) and `envPath`, while quickstart-bound repos continue using a single `template` field for template lineage.
- Build and release metadata now target Go 1.26.2, matching the current stable Go toolchain for distributed CLI builds.
- Standardize per-command `Example:` blocks across the entire command tree. Every Cobra command now ships at least one example, including the previously empty telemetry subcommands and the `mcp` parent.
- `agora project env` `--format` is now a typed enum (`dotenv | shell | envelope | json`) with a precedence-aware error message when combined with `--json` / `--shell`.
- Harden the published Docker image: pin Alpine 3.20, run as a non-root `agora` user (uid 10001) with `AGORA_HOME=/home/agora/.agora`, add `tini` as PID 1 for proper signal handling, set OCI labels (`org.opencontainers.image.*`), and default `CMD` to `--help` so `docker run ghcr.io/agoraio/agora-cli:latest` is self-explanatory.
- Rewrite `docs/llms.txt` to fix the outdated command list (`agora init`, `agora project doctor` instead of obsolete labels), document the new `--format envelope` exception for `agora project env`, link the Markdown-mirror docs, and expand the catalog of stable exit codes.
- Rename `agora quickstart list --verbose` to `--details`. The previous flag overloaded the `--verbose` name with a meaning ("show repository, runtime, and env details") completely different from the global `--debug` semantic, so we removed it as part of the broader `--verbose` cleanup. The JSON envelope key emitted under `data` was renamed from `verbose` to `details` to match.
- Rename the `agora config update --verbose` flag to `--debug` and rename the persisted config field from `verbose` to `debug`. Bump the on-disk config schema from version `2` to version `3`. **0.1.x configs auto-migrate**: any existing `verbose` key is silently promoted to `debug` on the first 0.2.0 launch, and the rewritten file no longer contains the legacy key. Users do not need to take any action.

### Removed

- **BREAKING**: Drop the legacy `--verbose` / `-v` global flag and the `AGORA_VERBOSE` environment variable. v0.2.0 ships only `--debug` / `AGORA_DEBUG` for the runtime log-echo control. Rationale: maintaining two names for the same flag indefinitely creates exactly the confusing DX the rename was meant to fix; the 0.1.9 → 0.2.0 boundary is the right place to make the break instead of carrying an alias forward as permanent technical debt. Migration: replace `--verbose` / `-v` with `--debug`, and `AGORA_VERBOSE=1` with `AGORA_DEBUG=1`. Persisted configs are auto-migrated (see Changed above).
- **BREAKING (installer)**: Drop the opt-in `--add-to-path` (`install.sh`) and `-AddToPath` (`install.ps1`) flags. Shell setup is now auto-on by default; opt out with the new `--no-path` / `--no-completion` / `--skip-shell` flags (or `-NoPath` / `-NoCompletion` / `-SkipShell` on Windows). Migration: drop `--add-to-path` from any pinned install command — the bare `curl ... | sh` (and `irm ... | iex`) now does the right thing. CI environments that explicitly want only the binary should switch to `--skip-shell`.
- **BREAKING (installer)**: Drop the `--completion auto|skip|bash|zsh|fish|powershell` flag in favor of `--no-completion` (and the umbrella `--skip-shell`). Auto-detect from `$SHELL` is the only supported wiring path; users who want a completion script for a shell different from `$SHELL` should run `agora completion <shell>` directly.

### Fixed

- Fix `--yes` / `-y` / `AGORA_NO_INPUT=1` so it never silently launches an OAuth browser flow in JSON, CI, or non-TTY contexts. Industry convention for `-y` is "accept the default for confirmation prompts", not "spawn a brand-new interactive flow"; those contexts now consistently fail fast with `AUTH_UNAUTHENTICATED`.
- Fix the MCP server's stdio scanner to allow JSON-RPC frames up to 4 MiB (was 64 KiB) so large `tools/call` payloads no longer truncate the loop.
- Fix the MCP `agora.init` tool to never read from `os.Stdin` (the JSON-RPC transport stream) or write to `os.Stderr`; `initProject` is now invoked with an empty in-memory reader and a discarded prompt writer.
- Fix the MCP server's notification handling to match JSON-RPC 2.0: any frame without an `id` is treated as a notification and produces no response (previously notifications without the `notifications/` method prefix received an `id: null` reply).
- Fix `printBlock` value-column truncation, which used to silently no-op because `COLUMNS` is a shell-internal variable and is rarely exported to child processes. The CLI now consults `COLUMNS` first (so users and tests can override) and falls back to `golang.org/x/term.GetSize` against stderr / stdout, with a "no terminal detected → don't truncate" safe default for log scrapers and CI build logs.
- Fix `agora open --target docs` URL resolution to be configurable: each target now reads from `AGORA_CONSOLE_URL` / `AGORA_DOCS_URL` / `AGORA_PRODUCT_DOCS_URL` (when set), falling back to the compiled-in canonical URLs. A new smoke test asserts every compiled-in URL parses, uses HTTPS, and has a host, and that `cliDocsURL` and `.github/workflows/pages.yml` stay in sync.
- Fix project-name shell completion so the on-disk cache is ignored when the local session is missing, empty, or locally expired.
- Fix bug report template references to use `agora project doctor --json`.
- Return structured `INIT_NAME_REQUIRED`, `AUTH_OAUTH_EXCHANGE_FAILED`, and `AUTH_OAUTH_RESPONSE_INVALID` errors for previously unclassified paths.

### Documentation

- Document the MCP transport caveat that `agora init`, `agora quickstart create`, `agora project create`, and `agora login` collapse their NDJSON progress event stream into the final `tools/call` result over MCP, since stdout is the JSON-RPC transport.
- README updates land in logical sections (Install requirements, Verifying releases, Docs index, Command Model additions, Troubleshooting redirect) without disturbing the marketing-first opening.
- `CONTRIBUTING.md` documents the branching model (`main` is releasable, topic branches off `main`), the commit-message convention, the optional DCO sign-off path, and the per-command example requirement for new commands.
- `docs/automation.md` adds a section documenting the `agora project env` raw-stdout exception and links the new envelope JSON Schema.
- `internal-docs/proposals/` introduces a new directory for deferred-implementation proposals (supply-chain hardening, CI matrix expansion, Sentry wire-up). Each proposal carries a `status: proposed`, `target-release: next` front-matter so contributors can see what's planned without bisecting branches.

## [0.1.9] - 2026-04-30

### Changed

- Add direct-installer provenance receipts (`agora.install.json`) and make `agora upgrade` use receipt-first install-method detection before falling back to package-manager path inference.

## [0.1.8] - 2026-04-30

### Fixed

- Preserve OAuth PKCE query parameters on Windows by opening browser login URLs through `rundll32 url.dll,FileProtocolHandler` instead of `cmd /c start`.
- Accept OAuth callbacks on both IPv4 and IPv6 localhost loopback addresses so Windows `localhost` resolution does not strand successful browser sign-ins.
- Update the release workflow output wiring to avoid self-referencing step outputs during dry-run and publish-mode setup.

## [0.1.7] - 2026-04-30

### Added

- Auto-detect CI environments (`CI`, `GITHUB_ACTIONS`, `GITLAB_CI`, `BUILDKITE`, `CIRCLECI`, `JENKINS_URL`, `TF_BUILD`) and automatically default `--output` to `json`, suppress the first-run config banner, and short-circuit interactive prompts. Explicit `--output` flags, user-set `AGORA_OUTPUT`, and `AGORA_DISABLE_CI_DETECT=1` always take precedence.
- Add a `.golangci.yml` ruleset (errcheck, govet, staticcheck, ineffassign, unused, gosec, bodyclose, errorlint, misspell, unconvert) and wire `golangci-lint v1.64.8` into the Linux CI matrix. The `make lint` target now runs `gofmt`, `golangci-lint`, and the error-code coverage audit together.
- Add an interactive sign-in prompt for human CLI sessions when an account connection is required and no local session exists. The prompt defaults to yes on Enter and launches the existing OAuth login flow.
- Re-enable the npm distribution channel (`agoraio-cli` wrapper plus six platform packages). The release workflow now downloads the GitHub release archives, verifies them against `checksums.txt` (SHA-256), stages binaries into platform packages, stamps the tag version into every `package.json`, and publishes all packages with `npm publish --provenance` (sigstore-backed supply-chain attestations).
- Add a post-publish smoke test that runs `npx --yes agoraio-cli@<tag> --version` with retry/backoff to catch registry-propagation or platform-package-mismatch bugs before users hit them.
- Add a `workflow_dispatch` trigger to the release workflow with a `dry_run` input so maintainers can validate npm packaging end-to-end without minting a real release.
- Enrich every npm `package.json` (wrapper + 6 platform packages) with `repository`, `homepage`, `bugs`, `license`, `author`, `keywords`, and `publishConfig.provenance` for a higher-quality npmjs.com listing and supply-chain attestation.
- Inject version, commit, and build date at release time and surface them through `agora version` and `--version`.
- Add `agora introspect`, `agora telemetry`, `agora upgrade` (alias `update`), and `agora open` for agent and human workflows.
- Add global `--pretty`, `--quiet`, and `--no-color` flags, plus `agora whoami --plain` for shell-friendly auth checks.
- Add `AGORA_AGENT` propagation into the API `User-Agent`, `project create --dry-run` / `--idempotency-key`, and `quickstart create --ref`.
- Add `quickstart list --verbose` for richer template details in pretty output.
- Honor `DO_NOT_TRACK=1` to disable telemetry without editing config.
- Add this changelog so users can review notable CLI changes from version to version.
- Add golden-file tests (`internal/cli/golden_test.go` + `testdata/golden/*.json`) for stable agent envelopes (`introspect` pseudoCommands, globalFlags, enums; `auth status` AUTH_UNAUTHENTICATED). Golden files can be regenerated with `go test ./internal/cli -run Golden -update` and must be committed alongside any contract change.
- Add an auto-generated CLI command reference at `docs/commands.md`. A new `cmd/gendocs` Go program walks the cobra tree and renders Markdown; `make docs-commands` regenerates it locally. CI fails on drift, and the release workflow attaches the regenerated reference as a GitHub release asset so the published doc never lies about the binary in the same tag.
- Generate SPDX 2.3 SBOMs (per archive + per Linux package) and Cosign keyless signatures for the `checksums.txt` file and every published Docker image. New verification recipes in `docs/install.md` show users how to verify with `cosign verify-blob` / `cosign verify` and audit dependencies with Grype against the published SBOMs.
- Add a global `--verbose` persistent flag that mirrors the existing `AGORA_VERBOSE=1` behavior — echoes structured log entries to stderr alongside the log file. Exit codes, JSON envelope shape, and NDJSON progress events are unchanged.
- `project doctor` now attaches a `suggestedCommand` to the two remaining blocking issues that were missing one (`APP_CREDENTIALS_MISSING` → `agora project show --project <id>`; `WORKSPACE_ENV_READ_FAILED` → `agora quickstart env write . --project <id> --overwrite`), so every blocking issue carries an actionable recovery hint for both human and agentic consumers.

### Changed

- `--quiet` now suppresses the success envelope in **both** pretty and JSON modes (previously it only suppressed pretty output). Errors still print on stderr; NDJSON progress events are still emitted because they are observability rather than results. Updated the flag help to reflect the new semantics.
- Standardize unauthenticated failures across API-touching commands to return exit code `3` with `error.code == "AUTH_UNAUTHENTICATED"` in JSON mode.
- Return `project doctor --json` readiness failures as `ok: false` with matching `meta.exitCode`, while preserving the diagnostic `data` payload.
- Improve project resolution to try project-ID lookups directly and paginate name searches, surfacing ambiguous matches instead of silently picking one.
- Return stable `error.code` values for project and quickstart failures (`PROJECT_NOT_SELECTED`, `PROJECT_NOT_FOUND`, `PROJECT_NO_CERTIFICATE`, `PROJECT_AMBIGUOUS`, `QUICKSTART_TEMPLATE_UNKNOWN`, `QUICKSTART_TARGET_EXISTS`, etc.) so scripts and agents can branch on them.
- Replace the OAuth callback page with a branded success view after sign-in.
- Prompt for an `init` template in interactive pretty-mode runs when `--template` is omitted, while keeping JSON, CI, and non-TTY runs strict.
- Print quickstart next steps from `quickstart create` and include `reusedExistingProject` in `init` results.
- Limit env file writes to runtime credential keys only, keeping project metadata in `.agora/project.json` and preserving existing `.env` / `.env.local` content.
- Update installer, README, install docs, and Homebrew formula references from `AgoraIO-Community/cli` to `AgoraIO/cli`.
- Keep automation non-interactive when auth is missing. JSON output, `AGORA_OUTPUT=json`, CI, and non-TTY runs still fail fast with the existing login-required error instead of prompting.
- Update `agora init` project reuse to prefer a project named `Default Project`, then the project with the latest `createdAt` value from the current results page.

### Fixed

- OAuth callback HTTP server now sets `ReadHeaderTimeout` (gosec G112 — Slowloris mitigation), even though it only listens on `127.0.0.1`.
- `agora upgrade` extraction (tar.gz and zip) now caps decompressed binary size at 256 MiB to defend against malicious release archives (gosec G110).

### Refactor

- Split `internal/cli/app.go` (1029 lines) into focused files for contributor velocity: `envelope.go` (JSON envelope + exit codes), `render.go` (pretty output dispatch), `paths.go` (config/session/context paths and `writeSecureJSON`), `config.go` (`appConfig` + defaults + env injection), `version.go` (build-time version vars). `app.go` now contains only the `App` struct, `Execute`, the output-mode resolver, and core helpers (378 lines, a 63% reduction). Behavior is unchanged; all existing tests pass.
- Extract introspection helpers (`buildIntrospectionData`, `buildCommandTree`, `commandHelpInfo`, `flagHelpInfo`, `pseudoCommandInfo`, `showAllHelp`, `nonTrivialDefault`) plus `buildIntrospectCommand` from `commands.go` into `introspect.go` so the agent-discovery surface lives in one file.
- Split `internal/cli/integration_test.go` (1330 lines) into command-area files (`integration_help_test.go`, `integration_quickstart_test.go`, `integration_init_test.go`, `integration_auth_test.go`, `integration_project_test.go`). `integration_test.go` now contains only shared helpers (`runCLI`, `fakeOAuthServer`, `fakeCLIBFF`, `createLocalGitRepo`, `parseAuthURL`, `persistSessionForIntegration`).
- Correct the npm wrapper's error-path URLs to `AgoraIO/cli`, matching the rest of the repo.
- Fix Cobra example formatting so the first example line keeps its indentation in command help.

### Documentation

- Add standard contributor surfaces: `CONTRIBUTING.md`, `CODE_OF_CONDUCT.md` (Contributor Covenant 2.1), `.github/pull_request_template.md`, and `.github/ISSUE_TEMPLATE/{config.yml,bug_report.yml,feature_request.yml}` so first-time contributors land on the standard GitHub forms instead of a blank issue.
- Document the new CI auto-detect behavior, the precedence order, and the escape hatch in `docs/automation.md`.
- Document the npm channel as `Available` in `docs/install.md` with install, pin, and update examples.
- Document the active npm release flow, the `NPM_TOKEN` and `id-token: write` requirements, the dry-run workflow_dispatch path, the pre-tag checklist, and the npm rollback procedure in `RELEASING.md`.
- Update `AGENTS.md` to reflect that npm publishing is active and to describe the checksum verification, provenance, and smoke-test additions.
- Add `npm install -g agoraio-cli` as an alternative install one-liner in the README.
- Document the interactive-auth behavior and `init` default-project fallback in `docs/automation.md`.
- Add `docs/error-codes.md` cataloguing stable `error.code` values and `docs/telemetry.md` covering telemetry controls and `DO_NOT_TRACK`.

## [0.1.6] - 2026-04-28

### Fixed

- Update GoReleaser Docker image and manifest templates to lowercase the GitHub repository owner before publishing to GHCR, which requires lowercase registry paths.

## [0.1.5] - 2026-04-28

### Changed

- Scope the release workflow to installer-supported artifacts while npm, Homebrew tap, and Scoop bucket publishing remain disabled.
- Keep GoReleaser archive naming stable for shell and PowerShell installers.
- Keep Docker image publishing through GoReleaser with per-architecture images and manifests.

## [0.1.4] - 2026-04-28

### Added

- Provide the native Agora CLI command model for auth, project management, quickstart setup, and the composed `init` onboarding flow.
- Support OAuth login and logout through `agora login`, `agora auth login`, `agora logout`, and `agora auth logout`.
- Support session inspection through `agora whoami` and `agora auth status`.
- Support project creation, selection, env export, env file writes, and readiness checks through the `project` command group.
- Support official quickstart cloning and template-specific env file generation through the `quickstart` command group.
- Support `agora init` as the recommended end-to-end onboarding command that creates or reuses an Agora project, clones a quickstart, writes env, persists context, and prints next steps.
- Support machine-readable JSON output for automation and agent workflows.
- Ship automated release packaging through GoReleaser, including cross-platform archives, Linux packages, Homebrew, Scoop, npm wrapper packages, Docker images, and install scripts.

[Unreleased]: https://github.com/AgoraIO/cli/compare/v0.2.13...HEAD
[0.2.13]: https://github.com/AgoraIO/cli/compare/v0.2.12...v0.2.13
[0.2.12]: https://github.com/AgoraIO/cli/compare/v0.2.11...v0.2.12
[0.2.11]: https://github.com/AgoraIO/cli/compare/v0.2.10...v0.2.11
[0.2.10]: https://github.com/AgoraIO/cli/compare/v0.2.9...v0.2.10
[0.2.9]: https://github.com/AgoraIO/cli/compare/v0.2.8...v0.2.9
[0.2.8]: https://github.com/AgoraIO/cli/compare/v0.2.7...v0.2.8
[0.2.7]: https://github.com/AgoraIO/cli/compare/v0.2.6...v0.2.7
[0.2.6]: https://github.com/AgoraIO/cli/compare/v0.2.5...v0.2.6
[0.2.5]: https://github.com/AgoraIO/cli/compare/v0.2.4...v0.2.5
[0.2.4]: https://github.com/AgoraIO/cli/compare/v0.2.3...v0.2.4
[0.2.3]: https://github.com/AgoraIO/cli/compare/v0.2.2...v0.2.3
[0.2.2]: https://github.com/AgoraIO/cli/compare/v0.2.1...v0.2.2
[0.2.1]: https://github.com/AgoraIO/cli/compare/v0.2.0...v0.2.1
[0.2.0]: https://github.com/AgoraIO/cli/compare/v0.1.9...v0.2.0
[0.1.9]: https://github.com/AgoraIO/cli/compare/v0.1.8...v0.1.9
[0.1.8]: https://github.com/AgoraIO/cli/compare/v0.1.7...v0.1.8
[0.1.7]: https://github.com/AgoraIO/cli/compare/v0.1.6...v0.1.7
[0.1.6]: https://github.com/AgoraIO/cli/compare/v0.1.5...v0.1.6
[0.1.5]: https://github.com/AgoraIO/cli/compare/v0.1.4...v0.1.5
[0.1.4]: https://github.com/AgoraIO/cli/releases/tag/v0.1.4

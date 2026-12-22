# Prompt: update Agora skills for dual-version CLI onboarding

Update our Agora developer and AI coding-agent skills for the agreed V2/V3 CLI onboarding model. Inspect CLI PR AgoraIO/cli#101 and its current help/automation contract before publishing commands: the selector is implemented on that PR, not yet a published CLI feature. Gate instructions on the installed CLI's actual capabilities; do not tell users an old binary supports new flags.

Product decisions:
- One current CLI supports both onboarding paths. V3 is recommended for new global apps. V2 is maintained legacy until an explicit sunset decision; do not invent a sunset date.
- Region comes from Console login/project context, not IP geolocation. The planned CN-to-v2 fallback is withdrawn: the v2 quickstarts currently use global endpoints/providers. CLI setup must stop in that context until owners verify a compatible configuration. New supported apps default to v3.
- Engine version belongs to a local app, not a remote Agora project. The same Agora project can be used by V2 and V3 applications. Do not infer the engine version from an App ID, project name, or arbitrary SDK dependency.
- Only global voice-agent or Platform init without an engine flag, engine environment override, explicit ref or saved default is eligible to save a first-use preference. Only interactive voice-agent runs prompt (Enter accepts V3); JSON/CI and Platform runs do not. Save the preference only after successful eligible init. It does not ask on every init. CN does not receive an unsupported V3 choice.
- Non-interactive/JSON/MCP workflows never prompt. The new-app regional/saved default applies unless explicitly overridden. One-off overrides must not change the saved default.

CLI interface in the feature branch:
- `agora init my-agent --template nextjs --engine-version 3 --ref main --project <project> --json`
- `agora init legacy-agent --template nextjs --engine-version 2 --ref v2 --project <project> --json`
- `AGORA_ENGINE_VERSION=2` is the environment override. Flag takes precedence.
- `agora config update --engine-version 2|3|auto` changes defaults for future global scaffolds; it never migrates an app. Write executable examples with one value, not the literal pipe expression.
- V3 clones main; V2 clones v2 in the same official repository. The owner has accepted main for Go, Python and Next.js; use explicit `--ref main`. Android follows a separate notice. The scenario (voice-agent versus platform) is separate from the engine version. Platform requires V3.
- New scaffolds record `.agora/engine.json`. Existing recorded apps keep their version; existing unrecorded apps are not guessed or upgraded. Env writes do not migrate SDKs or source code.
- Direct `agora convoai` commands are V3-only. V2 retains existing auth/project/configuration/quickstart workflows, not direct V2 REST management.
- Recipe selection supports catalog-declared `cli.engineVersions`. Inspect `recipes show --json` first; use explicit `--engine-version 2|3` only for declared versions. Legacy recipes without metadata retain no-selector behavior. Follow [recipe engine versions](../recipe-engine-versions.md); do not claim production recipes opted in without checking.

For automation, parse the documented NDJSON progress stream and terminal JSON envelope; never parse pretty output. Successful setup includes engineVersion, ref, and engineSelection with selected region, scope, message, v2Command and defaultCommand. `engine:selected` progress retains selection/recovery context if a later step fails. Preserve exit codes and structured ENGINE_VERSION_INVALID, ENGINE_VERSION_CONFLICT and ENGINE_VERSION_UNSUPPORTED errors. Never silently retry a V3 operation against V2 or another region. MCP init/quickstart create/env-write accept a per-call engineVersion string; verify tool metadata before use.

Keep customer secrets server-side, preserve existing credential conventions, and do not describe switching flags as migration. Link the separate migration-tool follow-up (#102). Deliver updated skills/examples, tests or walkthrough evidence for global defaults, explicit V2, regional rejection and unversioned legacy apps, plus remaining dependencies on the CLI release. Public docs are live with corrections in progress; skills may land afterward. Do not publish or invent compatibility claims ahead of implementation.

Correction from quickstart review: public-facing version guidance should say plain
v2/v3, without regional marketing labels. Technical errors must still accurately
explain unsupported configured regions. Do not recommend switching region to
bypass the guard. Published CLI users should use `quickstart create --ref v2`
until --engine-version ships. Python v3 is currently 3.0.0b1 (prerelease), whereas
Go/TypeScript are reported as stable 3.0.0; verify release status before making
stability claims. Do not describe the Python package as stable GA.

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

### Release handoff

Always specify a ref. Use v3 until a per-repository owner readiness notice AND a
skill update authorize main; do not switch merely because the dependency pin
looks ready. Explicit refs never prompt or change the saved CLI default. GitHub
default branches temporarily remain v2 to protect older CLIs.

SDK PRs are merged and tagged; publication is running. Release skills only after
packages are installable, quickstarts accepted and CLI published. Install v3 with
TypeScript `agora-agents@3`, Python `agora-agents==3.0.0b1` (disclose beta), and
Go `github.com/AgoraIO/agora-agents-go/v3@v3.0.0` plus /v3 imports. Android
quickstart backend follows Python guidance. npm latest remains v2 initially.

During transition verify commit pins against the selected SDK source; arbitrary
commit pins do not establish v3 compatibility. After readiness require published
v3 dependencies and flag commit pins for owner confirmation.

Prefer CLI quickstarts for new apps; do not impose a runtime quickstart gate on
documentation, payload examples, existing-app work or targeted migrations. Verify
the matching source and dependencies and use the migration checklist for v2 apps.
Reconcile any conflicting hard-block instructions and test both workflow types.

### Readiness notice received

Go, Python and Next.js main now contain v3 with published SDK pins. Their owner
confirms CI, CLI setup/credentials and live start/stop acceptance passed. Use
explicit `--ref main` for those v3 templates and `--ref v2` for v2. Do not introduce
new v3-branch references or commit pins. Transitional v3 branches will be removed
after CLI and skills ship; v2 remains the temporary GitHub default. Android awaits
its owner readiness confirmation. This notice supersedes transitional instructions
above for the three accepted repositories.

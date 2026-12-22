# CLI V3 engineering review

Completed December 21–22, 2026 for PR #101 on feat/convoai-v3-ga. This is an independent agent source review plus executed validation, not an external human approval or a claim of exhaustive service certification.

## Verdict

No confirmed release-blocking defect found in the reviewed CLI implementation and integrated npm packaging. Merge when the final hosted checks pass. Migration is an agreed post-release feature. No separate human review wait is imposed by this report; repository protection rules still apply.

## Scope reviewed

Existing onboarding first: explicit main/v3 and v2 selection, flag/environment/default precedence, noninteractive JSON behavior, successful-init preference persistence, preservation of existing applications, CN rejection before setup, Platform file boundaries and server credential injection.

Direct API: agent/session identifiers, pinned request/response schemas, auth failures and redaction, redirect refusal, no automatic mutation retries, caller-supplied idempotency keys and ETags, one-page pagination, and action response handling.

Distribution: exact-version platform dependencies, matching package identity, checksum-verified release archives, writes confined to package directories, global-vs-local upgrade behavior, and publication retry integrity. Manual dispatch is always nonpublishing; removed its misleading false option.

## Executed validation

- `GOTOOLCHAIN=go1.26.12 go test -count=1 ./...` — passed.
- `GOTOOLCHAIN=go1.26.12 PATH=/private/tmp/agora-v3-tools:$PATH LINT_GO_STRICT=1 make lint` — passed, including generated help and error-code audit.
- `GOTOOLCHAIN=go1.26.12 go vet ./...` — passed.
- `GOTOOLCHAIN=go1.26.12 make build` — passed.
- `GOTOOLCHAIN=go1.26.12 /private/tmp/agora-v3-tools/govulncheck ./...` — no reachable or imported-package vulnerabilities; four findings only in unused module packages. The scanner was rebuilt with the installed toolchain after an initial scanner/toolchain mismatch; the release scan explicitly uses Go 1.26.12.
- `GOTOOLCHAIN=go1.26.12 /tmp/cli-npm-test-venv/bin/python scripts/test-npm-install.py` — passed on macOS arm64/npm 12.1.0 against an isolated registry: installation, upgrade, aliases without Node, uninstall, npx recipe setup and npm exec.
- Live extended API acceptance: [results and request IDs](convoai-v3-acceptance.md). Thirty assertions plus expired-token rejection passed; disposable resource cleanup verified.

Other OS/architecture installation combinations are covered by the hosted npm matrix added to this PR; local execution on those targets is not claimed. Earlier six-target compilation evidence remains in the readiness report.

## Release handoff

Go, Python and Next.js main readiness was confirmed by their owner, including published SDK pins and live start/stop. Android main now pins Python 3.0.0b1 at bbb28dc; Android device testing is not claimed here. Use explicit refs while upstream default branches remain v2.

The repository's npm publication variable could not be confirmed by the API lookup (404). Before an authorized tag release, the release owner must configure NPM_PUBLISH_ENABLED=true and publisher credentials, verify exact-version installation, then deliberately promote a stable wrapper from next to latest. These are release execution steps, not evidence that packages were published by this review.

## Recipe version support added to this release

The owner expanded release scope to include version-aware recipes. Additive schema-version-1 cli.engineVersions metadata declares exact refs and optional per-version env/setup overrides. Selection is deterministic across CLI and MCP; incompatible selections are rejected before project mutation, legacy recipes retain their existing behavior, and engine metadata is local to the created app. No script from the catalog is executed by setup.

Local Git/catalog/BFF integration tests verify both branches, JSON output, metadata, env overrides, precedence, conflicts and preservation. Production catalog adoption and recipe runtime compatibility remain the recipe owners’ handoff; fixture tests do not establish live readiness of any particular recipe.

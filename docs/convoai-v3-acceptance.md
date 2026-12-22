# V3 extended CLI acceptance — December 21, 2026

Executed against the global GA API using the designated Testing project, verified through Console before mutations. These are actual CLI network requests, not mocked tests. Tested V3 runtime code at `031c1fe`; the release-preparation changes add regression tests, npm packaging and main-branch guidance without changing the API transport.

## Results

| Check | Result |
| --- | --- |
| invalid credentials produce sanitized AUTH_UNAUTHENTICATED exit 3 | Passed |
| create disposable agent | Passed |
| conditional agent update | Passed |
| stale ETag returns 412 | Passed |
| stale write preserves current state | Passed |
| start synthetic retention-enabled session | Passed |
| session running | Passed |
| identical replay is documented conflict without new start | Passed |
| conflicting reuse returns conflict | Passed |
| filter running returns only original session | Passed |
| filter running,stopped returns only original session | Passed |
| inject synthetic message | Passed |
| successful history contains injected synthetic message | Passed |
| create synthetic secret set | Passed |
| secret retrieval contains names without values | Passed |
| create write-only secret key | Passed |
| secret create-only conflict returns 412 | Passed |
| delete synthetic key | Passed |
| deleted key absent | Passed |
| list numbers for scheduled campaign | Passed |
| temporary number registration | Passed |
| create future scheduled campaign | Passed |
| retrieve scheduled campaign | Passed |
| campaign scheduled with zero calls | Passed |
| update scheduled campaign | Passed |
| scheduled campaign rejects pause with documented 409 | Passed |
| non-paused campaign rejects resume with documented 409 | Passed |
| cancel future campaign | Passed |
| campaign canceled without any calls | Passed |
| Naturally expired signed ConvoAI token | HTTP 401, AUTH_UNAUTHENTICATED, exit 3 |

The expired token was produced by Agora go-tokenbuilder v1.5.0 with a one-second expiry. No existing credential was rotated or revoked. Synthetic conversation history used the documented 30_days policy; no real-user content was supplied or copied to this report.

Campaign acceptance used a schedule seven days in the future and a fictional reserved destination. Create/get/update/cancel/delete passed with no dialing. Pause and resume on a scheduled campaign returned the documented 409 state conflict. An initial test incorrectly expected pause to succeed; after checking the pinned contract, the assertion was corrected and the complete suite rerun successfully. Positive pause/resume wire behavior is also covered by local HTTP regression tests. Successful transitions on a dialing campaign and inbound telephony are not claimed as live-tested; broader telephony/provider coverage remains follow-up testing, not a newly discovered CLI defect.

Cleanup verified: campaign, temporary number registration, synthetic secret set and saved agent absent (404); synthetic RTC session terminal. Existing resources were preserved. No credentials, phone numbers or conversation recordings are included here.

## Reproduction and evidence

Protected local harness commands (credentials are read from the ignored workspace env file):

```sh
python3 /private/tmp/agora-cli-v3-acceptance/remaining.py
python3 /private/tmp/agora-cli-v3-acceptance/expired.py
```

The reusable offline coverage is in `internal/cli/convoai_acceptance_test.go` and existing `convoai_test.go`; it runs in ordinary CI without credentials. The live harness is intentionally not shipped with workstation paths or credentials.

Selected sanitized request IDs:

- identical session idempotency replay: `fe619230-7304-47ee-ad29-b7ed08971b49` (HTTP 409).
- conflicting idempotency reuse: `c1c71e57-9125-4826-8e0d-cff79fc8e2e3` (HTTP 409).
- history of synthetic content: `02ebb435-f3c1-4a03-ac23-320b71c6a701` (HTTP 200).
- cleanup campaign deletion: `ced5aa67-4b82-424a-9e4b-7420dd903824` (HTTP 200).
- cleanup synthetic secret set: `aaf9c7a0-7075-4af6-b2d2-cbc39a4b2fff` (HTTP 200).

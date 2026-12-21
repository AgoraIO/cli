# V3 contract provenance

`openapi.json` is a lossless YAML-to-JSON conversion of
[platform/fern/openapi.yaml](https://github.com/AgoraIO-Conversational-AI/agora-agent-fern-config/blob/e7084832ec8d4fd9a15b75254bed09f495abf95c/platform/fern/openapi.yaml)
at Fern commit `e7084832ec8d4fd9a15b75254bed09f495abf95c` (PR #72).
Source YAML SHA-256: `813d2ab16044cc5a11b203435927c7d300e38a85dea657ae22b575d350a18611`.

```sh
ruby -ryaml -rjson -e 'puts JSON.pretty_generate(YAML.load_file(ARGV[0]))' /path/to/openapi.yaml > internal/cli/convoai/openapi.json
```

This supersedes the December 17 engineering snapshot. The contract has **36
operations**, including session history, and uses global/Japan GA origins with
`/v1/projects/{appid}`. Product V3 does not imply a `/v3` path.

Compared December 21 against the `openapi.yaml` files on all three SDK
`feat/v3-clause-ga-alignment` branches. All share Git blob
`d0b32e3f74fb72955b39eba78c5832d33ade6979`; every schema and path matches this
Fern snapshot. Their `release/v3-platform` branches still contain the older
32-operation contract (blob `63c72f44044f3400a5c1b61f89bda2d26e2aa1f4`).
Use the alignment branch file, not the older release branch or stale PR prose.

Confirmed changes: 72-hour lifecycle limits; nullable agent merge-patch fields
and variable options; nullable inbound routing; non-null create/update pipeline;
realtime turn detection and silence settings at pipeline level; extensible MLLM
vendors; restricted live model params; nullable session start timestamps; and
live session history. Provider availability remains a service-side decision.

The CLI keeps this snapshot unchanged. Structured requests reject unknown fields;
explicitly open maps remain open. Responses allow additive fields. Supplemental
validation enforces documented credential, endpoint, RTC identity and UTF-8 rules.
Realtime headers allow non-sensitive metadata only, without secret references.

The Idempotency-Key regex remains double-escaped upstream. The CLI enforces its
documented 1–256 printable ASCII non-space contract. This local validation
correction does not alter requests on the wire.

Fern #72 is still an open engineering PR. Matching SDK specs establish contract
alignment, not proof that the deployed service behaves identically. Authenticated
GA acceptance remains required. Migration integration is a separate follow-up.

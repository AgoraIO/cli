# V3 contract provenance

`openapi.json` is a lossless YAML-to-JSON conversion of the SDK release
[openapi.yaml](https://github.com/AgoraIO/agora-agents-ts/blob/046caf956451aa7908d32932df86a11bffdd4a4d/openapi.yaml),
commit `046caf956451aa7908d32932df86a11bffdd4a4d`.
Source YAML SHA-256: `f4ba431c60cd8d33834b9b5de4c22538bbe3a179bdde51b1fed579287de89386`.

```sh
ruby -ryaml -rjson -e 'puts JSON.pretty_generate(YAML.load_file(ARGV[0]))' /path/to/openapi.yaml > internal/cli/convoai/openapi.json
```

The Go, Python and TypeScript `release/v3-platform` specifications share Git blob
`ab5d5ee9f92058c8c6d54537115f13e8e524706e`. This snapshot matches all three,
including the global-only `servers` metadata. It contains **36 operations** and
uses `/v1/projects/{appid}`; product V3 does not imply a `/v3` path.

All paths and schemas also match Fern #72 at
`e7084832ec8d4fd9a15b75254bed09f495abf95c`. Only its server metadata differs:
Fern still lists Japan. Product direction is global-only for this release;
Japan is deferred to a separate future branch and is not a GA release blocker.
The CLI does not need to wait for a Fern metadata update.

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

Rechecked subsequent SDK release commits on December 21:
Go `c6324e46dc1a04e281f669ca44aa57647811b56e`,
Python `ae833b0299f2cba846001677ffd908be7ea4d46b`, and
TypeScript `65a33624c5103985a4e4c04f90bd6c1ac315a5da`.
All retain blob `ab5d5ee9f92058c8c6d54537115f13e8e524706e` and the source
SHA-256 above. Full parsed-document comparisons against the CLI JSON found zero
differences, including server metadata. No schema replacement is necessary.

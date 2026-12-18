# V3 contract provenance

`openapi.json` is a lossless YAML-to-JSON conversion of the engineering-supplied
`rest-api-platform.en.yaml`, supplied December 17, 2026. Source SHA-256:

```
64a30e0a03162a4b0b5a52647fc72aeb7c1e3e620e79a4ff4eecf7e33176550a
```

Reproduce with Ruby's standard library:

```sh
ruby -ryaml -rjson -e 'puts JSON.pretty_generate(YAML.load_file(ARGV[0]))' /path/to/rest-api-platform.en.yaml > internal/cli/convoai/openapi.json
```

The API has 35 operations and two server origins: `https://agents.api.agora.io`
and `https://jp.agents.api.agora.io`. The REST path is `/v1/projects/{appid}`;
the product version V3 does not imply a `/v3` path.

The CLI leaves the source unchanged. Request validation rejects additional
fields in structured objects to catch legacy fields and typos; explicitly open
maps (provider params, variable values, tool JSON schemas) stay open. Responses
allow additive fields. JSON Schema format assertions are enabled.

Documented semantic rules supplement the schema: saved credential references,
realtime/cascaded separation, RTC subscriber identities, provider endpoint rules,
session-only identifiers, and the 512 UTF-8 byte limit for speak.

The source Idempotency-Key regex contains double-escaped character ranges. The
CLI instead checks the documented 1–256 printable ASCII characters without
spaces. This is a local validation correction, not a wire-contract change.

Remaining inconsistencies needing the API/docs owners:

- The YAML header still calls the contract Preview and says realtime is omitted,
  although the body includes GA gateways and realtime operations.
- CascadedPipeline's prose allows `{}` as the default pipeline, but its schema
  requires `mode`, `llm`, and `tts`. Omit pipeline or use null until resolved.
- AgentUpdate's prose permits clearing greeting with null; its schema declares
  an object. The CLI follows the schema and does not silently rewrite it.
- The public docs and Go SDK release branch inspected during this work still
  include older routes/statuses. See the readiness report before rollout.

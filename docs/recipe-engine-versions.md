# Recipe engine versions

CLI recipe scaffolding supports v2 and v3 when the official catalog declares
compatible refs. This is part of the V3 CLI release, not migration of existing
applications or a claim that every production recipe is already version-aware.

## Catalog contract

Extend the existing schema-version-1 recipe detail's `cli` object with optional
`engineVersions`. Keys are engine majors `2` and `3`; each value declares a
required distinct, valid Git `ref` and optional version-specific `env`,
`installCommand` and `runCommand` overrides. Keep the existing base CLI env and
commands for compatibility. For example:

```json
{
  "engineVersions": {
    "2": { "ref": "v2" },
    "3": {
      "ref": "main",
      "env": {
        "examplePath": "server/.env.example",
        "targetPath": "server/.env.local",
        "appIdKey": "AGORA_APP_ID",
        "appCertificateKey": "AGORA_APP_CERTIFICATE"
      },
      "installCommand": "npm install",
      "runCommand": "npm run dev"
    }
  }
}
```

This example is the value added inside `cli`; paths and commands must come from
the selected recipe, not from this example. An env override replaces the complete
env block. Metadata is supported for AI recipes. Where v3 is unavailable, version-aware recipes
select their declared v2 variant and configure the area for the project's Console
region. Some regions need your own LLM and TTS keys. Do not add metadata until its refs,
SDK version, env contract and setup commands are verified. Version declaration
does not establish regional support; never silently route traffic to another Console region.

## Selection and automation

```sh
agora recipes show my-recipe --json
agora init my-app --recipe my-recipe --engine-version 3 --project Testing --json
agora init legacy-app --recipe my-recipe --engine-version 2 --project Testing --json
```

Selection precedence is explicit flag, `AGORA_ENGINE_VERSION`, a declared
compatible explicit ref, saved CLI preference, then v3 when declared (otherwise
v2). Contradictory version/ref choices fail; undeclared versions or refs must not
silently clone the default branch. Version-aware setup records the selected
engine/ref in `.agora/engine.json` and returns machine-readable selection guidance.
Recipe selection never prompts or saves a new global preference. It emits
`engine:selected` progress and `engineVersion`, `ref`, and `engineSelection` in
the terminal result. It does not migrate application code.

Recipes without metadata retain their previous no-selector workflow. An explicit
engine version or ref cannot be applied until the catalog opts that recipe in.
Unsupported versions or missing opt-in return `ENGINE_VERSION_UNSUPPORTED`;
conflicting or undeclared refs return `ENGINE_VERSION_CONFLICT`; malformed catalog
metadata returns `RECIPE_RESPONSE_INVALID`. Do not
infer its version from its name, GitHub default branch or npm latest.

## Publishing recipe metadata

Before declaring support for a version:

1. Verify maintained v2/v3 refs and published SDK pins.
2. Publish the backward-compatible metadata with correct per-version env and
   startup instructions.
3. Verify CLI cloning, credential writes, dependency installation and startup
   for every declared version. Record actual live acceptance separately.
4. Keep existing clients' base metadata valid and document the supported versions.

The CLI's fixture tests prove its catalog interpretation; they do not prove
production catalog adoption or live operation of every recipe.

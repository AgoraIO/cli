# Native Agora CLI distribution through npm

The npm release delivers the same Go executable as the corresponding GitHub release. The public npm channel is paused pending the first verified native release. The commands below describe that release.

## Installation and upgrades

| Task | Command |
| --- | --- |
| Global installation | `npm install -g agoraio-cli` |
| Check the installed version | `agora version --json` |
| Run without a global installation | `npx agoraio-cli@latest --help` |
| Upgrade the current global installation | `agora update` |
| Check for an upgrade | `agora update --check` |
| Install a specific version | `npm install -g agoraio-cli@<version>` |
| Uninstall | `npm uninstall -g agoraio-cli` |

Node and npm run the installation script. Both global commands, `agora` and `agoraio-cli`, run the Go executable with Node absent from PATH. npm remains necessary for subsequent package operations and for npx.

Installation requires Node 18 or newer, npm bin links, optional dependencies, and permission to run the wrapper's postinstall script. If npm requires explicit script approval, use `npm install -g --include=optional --allow-scripts=agoraio-cli agoraio-cli@<version>`.

For automated recipe initialization, authenticate first and run `npx --yes --allow-scripts=agoraio-cli agoraio-cli@<version> init my-demo --recipe <slug> --project <project-id> --json`. Read stdout one JSON object per line. Progress records precede the final envelope, whose `meta.exitCode` matches the process exit code. npm may fail during download or installation before Agora starts. In that case, handle the nonzero exit and read stderr for npm diagnostics. [CLI output contract](automation.md)

## Where the binary comes from

The npm registry hosts `agoraio-cli` and six platform packages. The wrapper pins its optional dependencies to its own exact version. Each platform package declares one operating system (darwin, linux or win32) and one architecture (arm64 or x64). npm selects the package for the user's platform.

For example, on an Apple Silicon Mac, npm downloads the wrapper and `agoraio-cli-darwin-arm64`. The platform package contains the release executable under `bin/agora` (on Windows, `bin/agora.exe`). Postinstall checks the package name and version, then hard-links the binary into the wrapper or copies it when the filesystem cannot create a hard link. npm handles tarball download, caching and integrity verification. User installation only needs the npm registry or a populated cache.

On macOS and Linux, npm creates two symlinks to the wrapper's declared bin target. Postinstall replaces that target with the native executable. On Windows, npm creates CMD and PowerShell shims for both aliases. They invoke the package's batch launcher, which runs the adjacent agora.exe. The initial launcher has no interpreter directive so npm can generate these Windows shims before postinstall runs.

## Existing users

Installing a new version replaces the globally managed 0.1.6 Node package or an earlier Go package. The aliases continue to work. The installer only writes inside the package directory. The Go CLI applies its normal configuration migration on first use. Authentication and project resolution use the CLI's existing storage rules. Test authenticated sessions and project bindings separately when assessing migration compatibility. Uninstall removes npm-owned binaries and aliases. User configuration and projects live outside that prefix.

With a global npm install, `agora update` resolves the running executable and checks the global command link to identify its npm prefix. It reads the registry’s latest version, installs that exact version into the same prefix, and verifies the new executable. The `agoraio-cli` alias follows the same procedure. This operation needs npm, Node and permission to run postinstall. Use `--check` to query the version without installing. Ordinary commands start the binary directly.

A standalone installation uses the existing Go self-updater. An npx invocation or a project-local npm installation returns manual upgrade guidance. The global npm update honors the same CI opt-in as the standalone updater.

## Release and recovery

1. Configure the GitHub Actions trusted publisher for `agoraio-cli` and an `NPM_TOKEN` with publish access to all six platform packages. Set the repository variable `NPM_PUBLISH_ENABLED` to true when ready to publish tagged releases.
2. After GoReleaser succeeds, CI checks each archive against its SHA-256 in the release manifest. It copies the corresponding executable into each platform package, pins all seven packages to the tag version and packs them. Manual dispatch uses the latest published release for a dry run.
3. CI publishes each platform tarball under the next tag and checks its registry integrity. It publishes the wrapper under next with provenance after all six checks pass. On retry, CI reuses only versions whose published integrity matches the packed tarball.
4. Verify the exact published version with global installation and npx. After acceptance, the npm package owner promotes a stable version with `npm dist-tag add agoraio-cli@X.Y.Z latest`. Keep prereleases on next.
5. To roll back the default for future installations, move latest to the last verified stable release. Existing users can install that version explicitly. Returning to the legacy Node release may require a compatible configuration schema.

For a failed npm publication, rerun only the failed npm job. Avoid rerunning an older release’s entire workflow: the existing S3 mirror can overwrite the stable `latest.json` pointer and mutable installer scripts. The promotion guard is tracked in [#115](https://github.com/AgoraIO/cli/issues/115).

## Verification

With Go, Git, Node and npm on PATH, install `jsonschema==4.26.0` in a Python virtual environment and run `python scripts/test-npm-install.py` from that environment. It builds two versioned binaries for the host, serves wrapper and platform packages from a temporary loopback npm registry, and exercises global installation, upgrades, both aliases with a restricted PATH, npm channel detection, removal and a fresh npm exec cache. It runs recipe initialization through npx with fresh and offline populated caches and checks progress, final envelopes, process exit codes and generated files. It also checks missing and mismatched platform packages. To verify all six platform tarballs against a downloaded release, run `scripts/pack-npm-release.sh vX.Y.Z ARCHIVE_DIRECTORY OUTPUT_DIRECTORY`. On Windows it also calls the PowerShell shim. Run it on each supported OS and architecture before promoting the first release. Check migration from the published 0.1.6 package and test the public registry separately.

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

Installation requires Node 18 or newer, npm bin links and permission to run the package's postinstall script. The installer uses curl and tar on macOS and Linux, and curl.exe and the ZIP-capable tar.exe on Windows. If npm requires explicit script approval, use `npm install -g --allow-scripts=agoraio-cli agoraio-cli@<version>`. Users whose policy disables lifecycle scripts can install the standalone release archive.

## Where the binary comes from

The npm registry hosts a single installer package, `agoraio-cli`. GitHub Releases hosts the Go binaries and checksums. The release workflow mirrors those files to the Agora CDN.

For example, installing `agoraio-cli@X.Y.Z` on an Apple Silicon Mac fetches `vX.Y.Z/checksums.txt` and `vX.Y.Z/agora-cli_vX.Y.Z_darwin_arm64.tar.gz` from the release download endpoint. The package version pins the binary version, including for npx and upgrades. Node's platform and architecture select the archive: macOS and Linux use tar.gz, Windows uses zip, and Node x64 maps to release amd64. Each OS also supports arm64.

By default the installer tries GitHub Releases first. If downloading either file fails, it requests both from the Agora mirror. A SHA-256 mismatch fails installation. Only a verified archive is unpacked, and the executable moves into place inside the npm package directory. Installation needs access to the registry and at least one release source.

The installer honors the existing `AGORA_INSTALL_SOURCE` values `auto`, `github` and `s3`. The default bases are `https://github.com/AgoraIO/cli/releases/download` and `https://dl.agora.io/cli/releases`. Use `RELEASES_DOWNLOAD_BASE_URL` or `S3_DOWNLOAD_BASE_URL` to point to a compatible release mirror.

On macOS and Linux, npm creates two symlinks to the wrapper's declared bin target. Postinstall replaces that target with the native executable. On Windows, npm creates CMD and PowerShell shims for both aliases. They invoke the package's batch launcher, which runs the adjacent agora.exe. The initial launcher has no interpreter directive so npm can generate these Windows shims before postinstall runs.

## Existing users

Installing a new version replaces the globally managed 0.1.6 Node package or an earlier Go package. The aliases continue to work. The installer only writes inside the package directory. The Go CLI applies its normal configuration migration on first use. Authentication and project resolution use the CLI's existing storage rules. Test authenticated sessions and project bindings separately when assessing migration compatibility. Uninstall removes npm-owned binaries and aliases. User configuration and projects live outside that prefix.

With a global npm install, `agora update` resolves the running executable and checks the global command link to identify its npm prefix. It reads the registry’s latest version, installs that exact version into the same prefix, and verifies the new executable. The `agoraio-cli` alias follows the same procedure. This operation needs npm, Node and permission to run postinstall. Use `--check` to query the version without installing. Ordinary commands start the binary directly.

A standalone installation uses the existing Go self-updater. An npx invocation or a project-local npm installation returns manual upgrade guidance. The global npm update honors the same CI opt-in as the standalone updater.

## Release and recovery

1. Configure the GitHub Actions trusted publisher for agoraio-cli. Set the repository variable NPM_PUBLISH_ENABLED to true when ready to publish tagged releases.
2. GoReleaser publishes the six archives and checksum manifest. The existing S3 mirror job copies them to the Agora CDN. Once mirroring succeeds, CI stamps the release version into the npm installer and packs it. A manual workflow dispatch only performs a publish dry run.
3. CI publishes the single installer tarball with provenance under the next tag. A retry compares tarball integrity before reusing a published version. A conflicting tarball requires a new version.
4. Verify the exact published version with global installation and npx. After acceptance, the npm package owner promotes a stable version with `npm dist-tag add agoraio-cli@X.Y.Z latest`. Keep prereleases on next.
5. To roll back the default for future installations, move latest to the last verified stable release. Existing users can install that version explicitly. Returning to the legacy Node release may require a compatible configuration schema.

## Verification

Run `python3 scripts/test-npm-install.py` from a checkout with Go, Node and npm. It builds two versioned binaries for the host, serves installer tarballs and release archives from temporary loopback endpoints, and exercises global installation, upgrades, both aliases with a restricted PATH, npm channel detection, removal and a fresh npm exec cache. It tests GitHub-first download, mirror fallback and checksum rejection. On Windows it also calls the PowerShell shim. Run it on each supported OS and architecture before promoting the first release. Check migration from the published 0.1.6 package and test the public registry separately.

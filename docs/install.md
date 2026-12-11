---
title: Install Agora CLI
---

# Install Agora CLI

This page lists the supported installation paths for Agora CLI and the direct installers for macOS, Linux, and Windows.

## Installer sources

Use the Agora CDN as the canonical installer source:

```bash
curl -fsSL https://dl.agora.io/cli/install.sh | sh
```

If the CDN is unavailable, use one of the GitHub-hosted copies:

```bash
# GitHub raw fallback
curl -fsSL https://raw.githubusercontent.com/AgoraIO/cli/main/install.sh | sh

# GitHub Pages fallback
curl -fsSL https://agoraio.github.io/cli/install.sh | sh
```

If GitHub is blocked but the Agora CDN is reachable, keep using the canonical
script and force binary downloads from the Agora mirror:

```bash
curl -fsSL https://dl.agora.io/cli/install.sh | AGORA_INSTALL_SOURCE=s3 sh
```

For PowerShell, use the equivalent source URLs:

```powershell
# Agora
irm https://dl.agora.io/cli/install.ps1 | iex

# Github Pages
irm https://agoraio.github.io/cli/install.ps1 | iex

# GitHub raw fallback
irm https://raw.githubusercontent.com/AgoraIO/cli/main/install.ps1 | iex
```

## Enterprise / locked-down environments

If your organization blocks pipe-to-shell installers, use one of these supported paths:

```bash
# Manual release archive download
curl -fsSLO https://github.com/AgoraIO/cli/releases/download/vX.Y.Z/agora-cli_vX.Y.Z_linux_amd64.tar.gz
curl -fsSLO https://github.com/AgoraIO/cli/releases/download/vX.Y.Z/checksums.txt
sha256sum -c checksums.txt --ignore-missing
```

Manual installs should verify SHA-256 at minimum; Cosign and SBOM verification are documented in [Security](#security). Enterprises may mirror the verified archive internally as long as the binary name remains `agora` / `agora.exe` on `PATH`.

The npm distribution is currently paused. The package currently published on npm may be stale and is not a supported installation path; use the standalone installer or a release archive instead.

## Direct Installers

### macOS, Linux, and Windows POSIX shells

Install the latest release:

```bash
curl -fsSL @@CLI_INSTALL_SH_URL@@ | sh
agora --help
```

> **Shell setup is auto-on.** The default install adds the install directory to your shell rc when `agora` isn't already on `PATH`, and writes a tab-completion script for the detected shell (bash, zsh, fish). Pass `--no-path`, `--no-completion`, or the umbrella `--skip-shell` to opt out granularly.

Install a pinned version:

```bash
curl -fsSL @@CLI_INSTALL_SH_URL@@ | sh -s -- --version 0.2.5
agora --help
```

Install to a user-writable directory:

```bash
curl -fsSL @@CLI_INSTALL_SH_URL@@ \
  | INSTALL_DIR="$HOME/.local/bin" sh
agora --help
```

Install only the binary (no shell modifications):

```bash
curl -fsSL @@CLI_INSTALL_SH_URL@@ | sh -s -- --skip-shell
```

Run a dry run before installing:

```bash
curl -fsSL @@CLI_INSTALL_SH_URL@@ | sh -s -- --dry-run
```

The shell installer supports macOS, Linux, and Windows POSIX shells such as Git Bash, MSYS2, and Cygwin. On macOS and Linux, the default install directory is `/usr/local/bin`; when that directory requires elevation and `sudo` is unavailable in the current shell, the installer falls back to a user-writable directory such as `$HOME/.local/bin`. On Windows POSIX shells, the default install directory is `$HOME/bin` and the installed binary is `agora.exe`.

The shell installer is idempotent. Re-running with the same `--version` will detect the existing install at the target install directory and exit successfully without re-downloading. Pass `--force` to reinstall.

### Windows (PowerShell)

The installer requires PowerShell 7+ (`pwsh`). Windows PowerShell 5.1 exits before making filesystem or network changes and prints the PowerShell 7 recovery commands.

Install the latest release:

```powershell
irm @@CLI_INSTALL_PS1_URL@@ | iex
agora --help
```

> The PowerShell installer wires the install directory onto your user PATH and writes a completion loader into your `$PROFILE` automatically. Pass `-NoPath`, `-NoCompletion`, or the umbrella `-SkipShell` to opt out granularly.

Install a pinned version:

```powershell
$env:VERSION = "0.2.5"
irm @@CLI_INSTALL_PS1_URL@@ | iex
agora --help
```

Install only the binary (no shell modifications):

```powershell
& ([scriptblock]::Create((irm @@CLI_INSTALL_PS1_URL@@))) -SkipShell
```

The Windows installer installs `agora.exe` into `%LOCALAPPDATA%\Programs\Agora\bin` by default.

#### Alternative: download first, then run

If execution policy blocks the installer, download it to disk and launch it in a new PowerShell 7 process with a process-scoped bypass:

```powershell
Invoke-WebRequest -Uri https://dl.agora.io/cli/install.ps1 -OutFile .\install.ps1
pwsh -NoProfile -ExecutionPolicy Bypass -File .\install.ps1
```

The process-scoped bypass does not override an organization-level `MachinePolicy` or `UserPolicy`. In a managed environment where Group Policy still blocks the script, ask an administrator to allow it or use a verified release archive instead.

### Direct GitHub fallback

The GitHub Pages URLs above are the recommended installer entry points.
If GitHub Pages is temporarily unavailable, or if you explicitly want to
fetch the installer script directly from GitHub, use the raw GitHub URLs:

```bash
curl -fsSL @@CLI_INSTALL_SH_FALLBACK_URL@@ | sh
```

```powershell
irm @@CLI_INSTALL_PS1_FALLBACK_URL@@ | iex
```

## Unix Installer Flags

```text
--version VERSION       Install a specific version (with or without leading 'v').
--dir INSTALL_DIR       Install directory (default: /usr/local/bin on macOS/Linux,
                        $HOME/bin on Windows POSIX shells).
--prerelease            Resolve latest including GitHub prereleases.
--list-versions         Print recent published versions and exit.
--force                 Reinstall even if the requested version is present, or
                        proceed past an existing managed install warning.
--replace-npm           If an existing npm-managed agora is detected, uninstall
                        agoraio-cli with npm before installing this binary.

# Shell integration (auto-on; pass an opt-out flag to disable)
--no-path               Don't append the install directory to your shell rc file.
--no-completion         Don't install shell completion.
--skip-shell            Umbrella for --no-path --no-completion.

--dry-run               Show what would happen without writing any files.
--uninstall             Remove the installer-managed binary and receipt.
--no-color              Disable colored output.
-q, --quiet             Suppress non-error output.
-v, --verbose           Verbose debug output (installer-internal; unrelated to
                        the agora CLI's --debug flag).
--installer-version     Print this installer's revision and exit.
-h, --help              Show full help.
```

## PowerShell Installer Parameters

```text
-Version <string>       Install a specific version.
-InstallDir <string>    Install directory (default: %LOCALAPPDATA%\Programs\Agora\bin).
-GitHubRepo <string>    Install from a fork or alternate repository.
-Force                  Reinstall even if the requested version is present.
-NoColor                Disable colored output.
-Uninstall              Remove the installer-managed binary and receipt.

# Shell integration (auto-on; pass an opt-out switch to disable)
-NoPath                 Don't add the install directory to your user PATH.
-NoCompletion           Don't wire completion into your PowerShell $PROFILE.
-SkipShell              Umbrella for -NoPath -NoCompletion.
```

If another managed `agora` install is detected, the installer refuses by default to avoid creating two installs that shadow each other on PATH. Uninstall the existing package first, then re-run the standalone installer. For global npm installs, `--replace-npm` can perform that migration for you. Pass `--force` only when you intentionally want a side-by-side install.

## Uninstall

Direct installer installs can be removed with:

```bash
curl -fsSL @@CLI_INSTALL_SH_URL@@ | sh -s -- --uninstall
```

On Windows PowerShell:

```powershell
& ([scriptblock]::Create((irm @@CLI_INSTALL_PS1_URL@@))) -Uninstall
```

Uninstall removes the binary and `agora.install.json` receipt from the install directory. It preserves config, session, context, and logs.

## Supported Environment Variables

Both direct installers support these core overrides:

- `GITHUB_REPO`: install from a fork or alternate repository.
- `VERSION`: install a specific version. Both `0.2.5` and `v0.2.5` are accepted.
- `INSTALL_DIR`: install to a custom directory.
- `GITHUB_TOKEN` or `GH_TOKEN`: optional GitHub token to avoid API rate limits when resolving the latest release.

Shell installer only:

- `NO_COLOR`: any non-empty value disables colored output.
- `SUDO`: command for privileged installs (default `sudo`; set to `doas`, `sudo -n`, or empty to disable elevation).
- `DOCS_URL`: alternate docs URL printed in the next-steps footer.
- `ISSUES_URL`: alternate issues URL printed in error messages.
- `INSTALLER_BASE_URL`: alternate canonical installer base URL printed in retry and migration messages for `AgoraIO/cli`.

Advanced or test overrides supported by both direct installers:

- `GITHUB_API_URL`: alternate API base URL.
- `RELEASES_DOWNLOAD_BASE_URL`: alternate release download base URL.
- `RELEASES_PAGE_URL`: alternate releases page URL used in error messages.
- `AGORA_INSTALL_SOURCE`: control the download source (`auto`, `github`, or `s3`; see [Mirror fallback](#mirror-fallback-for-restricted-networks)).
- `S3_DOWNLOAD_BASE_URL`: alternate S3/mirror base URL for versioned release archives (default `https://dl.agora.io/cli/releases`).
- `S3_LATEST_URL`: alternate URL for the mirror's `latest.json` (default `https://dl.agora.io/cli/latest.json`).

## Mirror fallback for restricted networks

The installers download from GitHub by default. When GitHub is unreachable
(blocked region, API rate limit, transient outage), they automatically fall
back to the Agora mirror at `https://dl.agora.io/cli` (CloudFront + S3).
Downloads are still verified against `checksums.txt` regardless of source.

Control the source with `AGORA_INSTALL_SOURCE`:

| Value | Behavior |
|-------|----------|
| `auto` (default) | GitHub first, mirror fallback |
| `github` | GitHub only, no fallback |
| `s3` | Mirror only, skip GitHub entirely |

Blocked-region one-liner (skips the GitHub timeout entirely):

```sh
curl -fsSL https://dl.agora.io/cli/install.sh | AGORA_INSTALL_SOURCE=s3 sh
```

Windows:

```powershell
$env:AGORA_INSTALL_SOURCE = 's3'; irm https://dl.agora.io/cli/install.ps1 | iex
```

Advanced overrides: `S3_DOWNLOAD_BASE_URL` (default
`https://dl.agora.io/cli/releases`) and `S3_LATEST_URL` (default
`https://dl.agora.io/cli/latest.json`).

**Limitation:** `--prerelease` and version listing require GitHub; the mirror
only tracks the latest stable release. In a fully blocked region, pin an
explicit `--version` to install from the mirror.

## Exit Codes

Both `install.sh` and `install.ps1` use the same stable exit-code contract for scripted callers:

| Code | Meaning                                                                                                                        |
| ---- | ------------------------------------------------------------------------------------------------------------------------------ |
| 0    | success (or already at target version on idempotent re-run)                                                                    |
| 1    | generic / unknown error                                                                                                        |
| 2    | invalid arguments                                                                                                              |
| 3    | missing prerequisite (`curl`/`wget`, `tar`/`unzip`, `sha256sum`, ... — Unix only)                                              |
| 4    | unsupported platform / architecture                                                                                            |
| 5    | network or download failure                                                                                                    |
| 6    | checksum verification failed                                                                                                   |
| 7    | install or permission failure (non-writable dir, sudo, or refused to overwrite a managed install)                              |
| 8    | post-install verification failed                                                                                               |

### Idempotent re-runs

Both installers short-circuit with exit `0` when the target install path already contains the target version. Pass `--force` (Unix) or `-Force` (PowerShell) to reinstall anyway.

### Managed-install detection

Both installers refuse to overwrite an `agora` binary that came from a package manager and exit `7` with a recommended upgrade command. Uninstall the package-manager version before switching to the standalone installer. For global npm installs on Unix shells, `--replace-npm` can run `npm uninstall -g agoraio-cli` before installing the standalone binary. Use `--force` / `-Force` only for intentional side-by-side installs.

| Manager                | Detected by                                                  | Recommended upgrade         |
| ---------------------- | ------------------------------------------------------------ | --------------------------- |
| Homebrew (Unix)        | executable linked to the `agora-cli` keg in the Homebrew Cellar | `brew upgrade agoraio/tap/agora-cli` |
| npm (Unix and Windows) | binary path under `npm prefix -g`                            | `npm uninstall -g agoraio-cli` or re-run the installer with `--replace-npm` |
| Scoop (Windows)        | `$env:SCOOP` or path contains `\scoop\shims\`                | `scoop update agora`        |
| Chocolatey (Windows)   | `$env:ChocolateyInstall` or path contains `\chocolatey\bin\` | `choco upgrade agora`       |
| winget (Windows)       | path contains `\WinGet\Packages\`                            | `winget upgrade Agora.Cli`  |

### Install receipt and upgrades

Direct installer runs (`install.sh` and `install.ps1`) write `agora.install.json` next to the installed binary after the binary has been downloaded, checksum-verified, installed, and smoke-tested. Direct self-updates refresh the same receipt after replacing the binary. The receipt records the install method, install path, version, timestamp, and installer source so `agora upgrade` can choose the right update path without relying on shell environment variables.

`agora upgrade` uses this order:

1. Read and validate the adjacent `agora.install.json` receipt.
2. Fall back to the resolved binary path for package-manager installs (`node_modules`, Homebrew `Cellar`, Scoop, Chocolatey, or winget paths).
3. Fall back to the direct installer path when the binary is named `agora` / `agora.exe` and no package-manager path is detected.
4. Report `unknown` for development/test binaries where the install method cannot be verified.

Direct-installer installs self-update in place. Package-manager installs print the package-manager command and exit successfully so the package manager remains the owner of the installed files.

### Release archive naming

GitHub release archives follow this pattern:

| Release version | Archive prefix | Example |
| --------------- | -------------- | ------- |
| v0.1.7 – v0.2.0 | `agora-cli-go_v*` | `agora-cli-go_v0.2.0_linux_amd64.tar.gz` |
| v0.2.1 and later | `agora-cli_v*` | `agora-cli_v0.2.1_linux_amd64.tar.gz` |

`install.sh`, `install.ps1`, and `agora upgrade` (v0.2.1+) select the correct prefix from the target release version. Binaries installed from v0.1.7–v0.2.0 that fail to self-update across the rename should re-run the installer once — see [troubleshooting.md](troubleshooting.md#upgrade-from-v017v020-fails).

## Build From Source

Requirements:

- Go toolchain from `go.mod`
- `git`

```bash
go build -o agora .
./agora --help
```

## Package Channels

| Channel                                  | Status                                              | Command                                                                                              |
| ---------------------------------------- | --------------------------------------------------- | ---------------------------------------------------------------------------------------------------- |
| Shell installer                          | Available                                           | `curl -fsSL @@CLI_INSTALL_SH_URL@@ \| sh`                     |
| Windows PowerShell                       | Available                                           | `irm @@CLI_INSTALL_PS1_URL@@ \| iex`                          |
| Linux `.deb` / `.rpm` / `.apk` artifacts | Available on GitHub releases                        | Download the package for your distro from the release page.                                          |
| apt repository                           | Available when `apt-repo.yml` publishes the release | Use the signed repository documented by the release.                                                 |
| Docker / GHCR                            | Available when release images publish               | `docker run --rm ghcr.io/agoraio/agora-cli:latest --help`                                            |
| npm wrapper                              | Paused; published package may be stale             | Use the shell installer or download a release archive.                                               |
| Homebrew (macOS and Linux)               | Stable releases for arm64 and amd64                 | Follow the [Homebrew installation steps](#homebrew). |
| Scoop                                    | Coming soon                                         | Use the direct installer. |

### Homebrew

Register the CLI repository as a tap once, then install the formula:

```sh
brew tap agoraio/tap https://github.com/AgoraIO/cli
brew install agoraio/tap/agora-cli
agora version --json
```

Homebrew verifies the platform archive against the SHA-256 in the formula. It downloads from the Agora CDN with GitHub Releases as a mirror. Run `brew upgrade agoraio/tap/agora-cli` to upgrade or `brew uninstall agoraio/tap/agora-cli` to uninstall. To also remove the tap, run `brew untap agoraio/tap`.

### npm distribution

The npm distribution is paused while its release credentials and published package versions are brought back into alignment. Do not install `agoraio-cli` from npm until this documentation is updated to announce that the channel is available again. If an older npm-managed installation is already present, migrate to the standalone installer with `--replace-npm` or remove it with `npm uninstall -g agoraio-cli` first.

## Shell Completion

Generate completion scripts with Cobra's built-in command:

```bash
agora completion bash
agora completion zsh
agora completion fish
agora completion powershell
```

For one-off shell sessions, source the generated script according to your shell's completion setup.

## Troubleshooting

### GitHub API rate limits

The direct installers call the GitHub REST API only when resolving the latest release. The binary download itself uses public release URLs and does not require authentication.

If latest-version resolution fails, pin `VERSION` first — that skips the API lookup entirely:

```bash
curl -fsSL @@CLI_INSTALL_SH_URL@@ | sh -s -- --version 0.2.5
```

If you must resolve latest from a shared IP (for example CI) and hit GitHub's unauthenticated API rate limit, optionally provide `GITHUB_TOKEN` or `GH_TOKEN`:

```bash
GITHUB_TOKEN=your-token-here sh install.sh
```

```powershell
$env:GITHUB_TOKEN = "your-token-here"
& ([scriptblock]::Create((irm @@CLI_INSTALL_PS1_URL@@)))
```

### Permission errors

- On macOS and Linux, prefer `INSTALL_DIR="$HOME/.local/bin"` if you do not want `sudo`. The installer refuses to prompt for `sudo` when `stdin` is not a TTY (the typical `curl | sh` case) and falls back to a user-writable default when possible.
- On Windows, choose a writable `-InstallDir` or run PowerShell elevated if you are installing into a system directory.

### "Detected managed install"

The shell installer refuses to install over an existing managed `agora` to avoid creating two installs that shadow each other on PATH. Either:

- Keep using the existing install, or
- Uninstall the existing package, then re-run the standalone installer:

  ```bash
  curl -fsSL @@CLI_INSTALL_SH_URL@@ | sh
  ```

- If it is npm-managed, re-run the installer with `--replace-npm` to run `npm uninstall -g agoraio-cli` before installing the standalone binary.
- Re-run the installer with `--force` only if you intentionally want a side-by-side install.

### PATH issues

If `agora` installs successfully but is not found, you most likely ran the installer with `--no-path` / `--skip-shell` (or `-NoPath` / `-SkipShell` on Windows). The default install wires PATH automatically.

- macOS, Linux, and Windows POSIX shells: re-run the installer **without** the `--no-path` / `--skip-shell` flag, or add `INSTALL_DIR` to your shell profile manually, for example `export PATH="$HOME/.local/bin:$PATH"`.
- Windows: re-run `install.ps1` without `-NoPath` / `-SkipShell`, or add `%LOCALAPPDATA%\Programs\Agora\bin` to your user PATH manually, then open a new terminal.

### Checksum failures

The installers verify release artifacts against the published `checksums.txt`. If checksum verification fails, the installer prints the expected and actual SHA256 and exits with code `6`. Do not continue with the install. Retry the download, confirm the requested version exists on the GitHub release, and check whether a proxy or cache is rewriting downloads.

### Proxies and restricted networks

The installers rely on your platform's normal HTTP proxy settings. If downloads fail behind a corporate proxy, retry with the appropriate proxy environment configured and prefer a pinned `VERSION`. The Unix installer enables `curl --retry 3 --retry-connrefused` with sane connect and total timeouts by default.

## Security

The shell installer:

- Restricts `curl` to `--proto =https --tlsv1.2`, refusing plain HTTP and legacy TLS when `curl` is used.
- Verifies every artifact against the published `checksums.txt` before installing.
- Installs atomically: the binary is written to a temp path inside `INSTALL_DIR` and renamed only after extraction and checksum verification succeed. Interrupted runs leave no partial binary behind.

For CI, automation, and reproducible environments, pin `VERSION` explicitly instead of relying on the latest release lookup.

### Verify release artifacts (Cosign + SBOM)

Every release is signed with [Cosign](https://docs.sigstore.dev/cosign/overview/) using GitHub Actions OIDC (keyless mode) and ships an [SPDX 2.3](https://spdx.dev/) SBOM per archive and per Linux package. To verify the `checksums.txt` file before trusting any artifact:

```bash
TAG=vX.Y.Z
ASSET_BASE="https://github.com/AgoraIO/cli/releases/download/${TAG}"
curl -fsSLO "${ASSET_BASE}/checksums.txt"
curl -fsSLO "${ASSET_BASE}/checksums.txt.sigstore.json"

cosign verify-blob \
  --certificate-identity-regexp '^https://github.com/AgoraIO/cli/' \
  --certificate-oidc-issuer 'https://token.actions.githubusercontent.com' \
  --bundle checksums.txt.sigstore.json \
  checksums.txt
```

Once `checksums.txt` is verified, the existing SHA-256 entries inside it transitively cover every release archive.

The published Docker images are also signed:

```bash
cosign verify "ghcr.io/agoraio/agora-cli:${TAG#v}" \
  --certificate-identity-regexp '^https://github.com/AgoraIO/cli/' \
  --certificate-oidc-issuer 'https://token.actions.githubusercontent.com'
```

To audit dependencies, download the `*.spdx.json` SBOM that ships next to each archive (e.g. `agora-cli_v0.2.5_linux_amd64.tar.gz.spdx.json`) and feed it to a scanner such as [Grype](https://github.com/anchore/grype):

```bash
grype sbom:agora-cli_v0.2.5_linux_amd64.tar.gz.spdx.json
```

---
description: Choose a Glade version or folder, check a download, update Glade or build it from source.
pageType: guide
canonicalTask: /guide/installation
---

# Install options

<script setup>
import releaseManifest from '../../release-manifest.json'
</script>

[Get started](/get-started) installs Glade with one command. This page has the other ways: a chosen version or folder, release checks, a manual download, updates and source builds.

Stable download release: **{{ releaseManifest.version }}**

## Before you start

Required:

- A supported OS and CPU pair, listed below.
- `curl`, a working Python 3, `mkfifo`, and either `shasum` or `sha256sum`.
  Python 3 coordinates the installation lock. On macOS, install the Xcode
  Command Line Tools with `xcode-select --install` or put another Python 3 on
  your `PATH`.

Optional:

- The GitHub CLI (`gh`) enables attestation verification.

No Salesforce project, login or editor is needed to install.

## Supported release archives

| OS | CPU | Status |
| --- | --- | --- |
| macOS | arm64 | supported release archive |
| macOS | amd64 | supported release archive |
| Linux | amd64 | supported release archive |
| Linux | arm64 | supported release archive |
| Windows | amd64 | release archive (zip) in releases that passed the Windows check |
| Windows | arm64 | release archive (zip) in releases that passed the Windows check |

On Windows, install with PowerShell. The rest of this page shows macOS and Linux commands; [Windows install](https://github.com/glade-sh/glade/blob/main/docs/INSTALL.md#windows-install) has the Windows settings and uninstall.

```powershell
irm https://glade.sh/install.ps1 | iex
```

## Install and verify

```bash
curl -fsSL https://glade.sh/install.sh | sh
export PATH="$HOME/.local/bin:$PATH"
glade version
```

The script installs the `glade` binary, including parser support, to
`~/.local/bin`. It installs the LWC runtime/toolchain and bundled editor assets
under `~/.local/share/glade` by default. Set `GLADE_INSTALL_DIR` and
`GLADE_HOME` to change those destinations.

`glade version` prints the installed version. This site's release snapshot is **{{ releaseManifest.version }}**; the download channel can move ahead before the site rebuilds. If the shell cannot find `glade`, run the `export` line again.

To keep this `PATH` in new terminals, run the line for your shell. Pick one:

::: code-group

```bash [zsh]
printf '%s\n' 'export PATH="$HOME/.local/bin:$PATH"' >> "$HOME/.zshrc"
```

```bash [bash]
printf '%s\n' 'export PATH="$HOME/.local/bin:$PATH"' >> "$HOME/.bashrc"
```

:::

For a bash login shell, use `~/.bash_profile` if it does not already load
`~/.bashrc`.

Override both destinations:

```bash
curl -fsSL https://glade.sh/install.sh | env GLADE_INSTALL_DIR=/usr/local/bin GLADE_HOME="$HOME/.local/share/glade" sh
```

Or pin a release instead:

```bash
curl -fsSL https://glade.sh/install.sh | env GLADE_VERSION=vX.Y.Z sh
```

Replace `vX.Y.Z` with the published release you reviewed.

### Require release attestations

The installer verifies the archive's SHA-256 before extraction and stops if
verification fails. If `gh` is available, it also verifies release-workflow
provenance and the CycloneDX attestation before extraction. Without `gh`, the
installer reports that it skipped provenance verification and requires the
checksum to pass.

To require both attestations, install `gh` and run:

```bash
curl -fsSL https://glade.sh/install.sh | env GLADE_REQUIRE_PROVENANCE=1 sh
```

The installer prefers the per-archive Sigstore provenance bundle and can fetch
public attestations without a GitHub login. If public lookup fails, sign in
with `gh auth login` and retry. See [installer
troubleshooting](/help/#the-installer-stops).

## Manual download

Get `SHA256SUMS.txt` and `glade_vX.Y.Z_<os>_<cpu>.tar.gz` from
[GitHub Releases](https://github.com/glade-sh/glade/releases) or
`https://downloads.glade.sh/vX.Y.Z/<filename>`. Replace `vX.Y.Z` with the
published tag. For `<os>`, choose `darwin` for macOS or `linux`. A Windows
archive is `glade_vX.Y.Z_windows_<cpu>.zip`. For
`<cpu>`, choose `arm64` for Apple silicon or other ARM64 systems, or
`amd64` for x86-64. The `glade-release-artifacts-*.tar.gz` asset is the
release audit bundle.

Use the [manual install steps](https://github.com/glade-sh/glade/blob/main/docs/INSTALL.md#manual-install)
to verify the checksum with `shasum` or `sha256sum` before extracting and
installing the archive. Stop if verification fails.
See the [release asset list](https://github.com/glade-sh/glade/blob/main/SECURITY.md#release-assets)
for the SBOM, the Sigstore provenance bundle, the required CI attestation, and the Salesforce release authority file.

## Update

Preview the installer command before allowing self-replacement:

```bash
glade update --dry-run
GLADE_UPDATE_ALLOW_SHELL=1 glade update
glade version
```

`glade update` updates the directory that contains the current `glade` binary.
The environment guard keeps self-replacement explicit.

## Build from source {#build-from-source}

For work on Glade itself or unreleased changes. You need the Go version in [`go.mod`](https://github.com/glade-sh/glade/blob/main/go.mod), Git, and a C compiler with CGO enabled (on a Mac, the Xcode Command Line Tools; on Debian or Ubuntu, `build-essential`).

```bash
git clone https://github.com/glade-sh/glade.git
cd glade
CGO_ENABLED=1 go build -o bin/glade ./cmd/glade
./bin/glade version
./bin/glade doctor --json
```

Check `parserOK` in the `doctor` output: a build without CGO has no working parser, and a successful `version` does not prove one. Other findings depend on the project. A source build may report a development version and leaves out the LWC toolchain; to preview LWC, run `./bin/glade toolchain install --from .` in the checkout. For CI, check out a release tag or commit. Then use the full path to `bin/glade` from your project folder.

To test a change, run the package you changed and the repository guard. [Checks for each surface](https://github.com/glade-sh/glade/blob/main/docs/AI_SETUP.md#validation-by-surface) and the [contributor docs](/maintainer/) have the rest.

```bash
CGO_ENABLED=1 go test ./internal/<package> -run '^TestName$'
CGO_ENABLED=1 go test ./internal/repoguard
```

## Next {#continue-in-a-project}

[Run your first test](/get-started). `glade doctor` checks a project, not the installation, so run it inside one, after `glade init` if it reports no `glade.yml`.

<div class="docs-route-grid docs-install-grid">
  <a class="docs-route-card docs-install-card" href="/guide/security-trust#release-proof"><strong>Verify a release</strong><span>Checksums, SBOM and attestations.</span></a>
  <a class="docs-route-card docs-install-card" href="/guide/editor"><strong>VS Code extension</strong><span>Install the bundled extension.</span></a>
  <a class="docs-route-card docs-install-card" href="/guide/workflows/ci"><strong>Install in CI</strong><span>Pin a version in a workflow.</span></a>
</div>

[Security](/guide/security-trust) is the canonical manual verification path. The [verification-only script](https://github.com/glade-sh/glade/blob/main/scripts/verify-release-download.sh) checks the checksum, provenance and CycloneDX attestation without extracting or running Glade.

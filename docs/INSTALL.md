# Install Glade

`glade` is distributed as a CLI binary with bundled runtime and editor assets.
Release artifacts are parser-capable CGO builds for macOS and Linux on amd64 and
arm64, and for Windows in the releases that passed the Windows check. Release tooling writes `SHA256SUMS.txt` and a CycloneDX SBOM for
each platform archive.

Project home: <https://glade.sh>

This page is the repository companion to [Installation](https://glade.sh/guide/installation) on the site.

## One-line install

The installer supports macOS and Linux on arm64 and amd64. It needs `curl`, a
working Python 3, `mkfifo`, and either `shasum` or `sha256sum`. Python 3
coordinates the installation lock. On macOS, install the Xcode Command Line
Tools with `xcode-select --install` or put another Python 3 on your `PATH`.
The GitHub CLI (`gh`) is optional. It enables attestation verification.

```bash
curl -fsSL https://glade.sh/install.sh | sh
```

The script installs the `glade` binary, including parser support, to
`~/.local/bin`. It installs the LWC runtime/toolchain and bundled editor assets
under `~/.local/share/glade` by default. Set `GLADE_INSTALL_DIR` and
`GLADE_HOME` to change those destinations. Override both destinations or pin a
version when needed:

```bash
curl -fsSL https://glade.sh/install.sh | env GLADE_INSTALL_DIR=/usr/local/bin GLADE_HOME="$HOME/.local/share/glade" sh
curl -fsSL https://glade.sh/install.sh | env GLADE_VERSION=vX.Y.Z sh
```

Then check the binary:

```bash
export PATH="$HOME/.local/bin:$PATH"
glade version
```

To keep this `PATH` in new terminals, use the line for your shell:

```bash
printf '%s\n' 'export PATH="$HOME/.local/bin:$PATH"' >> "$HOME/.zshrc"  # zsh
printf '%s\n' 'export PATH="$HOME/.local/bin:$PATH"' >> "$HOME/.bashrc" # bash
```

For a bash login shell, use `~/.bash_profile` if it does not already load
`~/.bashrc`.

`glade doctor` is project-aware. Run it after initializing Glade inside a
Salesforce DX project, as shown in [First Project Run](#first-project-run).

Projects that execute DataWeave scripts can install the native Go helper:

```bash
glade toolchain install dataweave
glade toolchain status dataweave
```

The release binary verifies the downloaded helper before installing it. No JDK
is required. See [DataWeave scripts](LOCAL_TESTING.md#dataweave-scripts) for
installation from a source checkout.

## Security verification

The installer requires a unique, valid SHA-256 entry for the selected archive.
It verifies the archive digest before extraction. With `gh` installed, the
installer also verifies release-workflow provenance and the CycloneDX
attestation. A failed check stops installation. Without `gh`, the installer
reports that it skipped provenance verification and requires the checksum to pass.

To require both attestations, install `gh` and run:

```bash
curl -fsSL https://glade.sh/install.sh | env GLADE_REQUIRE_PROVENANCE=1 sh
```

The installer prefers the per-archive Sigstore provenance bundle. It can use
GitHub's public attestation API for the separate CycloneDX attestation and for
older releases without a bundle. If public lookup fails, sign in with
`gh auth login` to let `gh` fetch the attestations.

An installer fetched and run directly from `glade.sh` is itself trusted at
download time; a substituted installer could bypass these checks.
`glade update` runs the installer embedded in the installed binary, which
checks the downloaded archive before replacing the installation.

Use the verification-only helper in the [Security Policy](../SECURITY.md#verify-a-release-archive).
From a reviewed repository checkout, run:

```bash
sh scripts/verify-release-download.sh
```

The helper requires `curl`, `jq`, `gh`, `awk`, `mktemp`, `uname`, and either
`shasum` or `sha256sum`. It stops at every failed gate, retains the downloaded
files for inspection, and does not extract, install, or execute Glade.

The matching `<archive>.sbom.json` lists dependencies from `go.mod` and
the bundled JavaScript lockfiles. When `SHA256SUMS.txt` includes an SBOM entry,
verify it before reviewing the file. For an older release whose list covers
only platform archives, verify the archive's CycloneDX attestation and review
the verified predicate as the dependency inventory.

## Update

Use the same installer path for upgrades:

```bash
glade update --dry-run
GLADE_UPDATE_ALLOW_SHELL=1 glade update
glade version
```

`glade update` prints an executable update command before it runs. It updates the
directory that contains the current `glade` binary. The environment guard keeps
self-replacement explicit. For a marked Homebrew installation, `glade update`
prints `brew upgrade glade-cli`. Run that command to update the formula.

Managed installations use an installation lock to protect files during updates
and reads. If Glade cannot open or create that lock, it refuses to use the
managed installation rather than reading files while an update may be active.
For a shared installation, ask its owner to make the existing lock readable to
the users who need it, or select a separately managed installation you can
access. The installer and updater also require permission to acquire the lock.

## Install the VS Code extension

Release archives include the Glade VS Code extension at
`share/glade/editor/vscode-glade.vsix`. After the `glade` binary is on your
path, check the editor install path and install the bundled extension:

```bash
glade editor doctor vscode
glade editor install vscode --force
glade editor doctor vscode --editor cursor
glade editor install vscode --editor windsurf --force
```

Open a Salesforce DX project in VS Code. Diagnostics need the `glade.enableLsp`
setting. The extension adds Glade Home, a Glade
Activity Bar, native Test Explorer entries, local CodeLens actions, DAP debug
launches, named local data environments, Apex & SOQL scratch buffers, and a
Plugins view for linked and installed plugin actions. See [EDITOR.md](EDITOR.md).

## Shell completion

`glade` can print completion scripts for bash, zsh, and fish:

```bash
glade completion bash
glade completion zsh
glade completion fish
```

For a one-session bash install:

```bash
source <(glade completion bash)
```

For zsh, save the completion function in your home directory.

```bash
mkdir -p ~/.zsh/completions
glade completion zsh > ~/.zsh/completions/_glade
```

Add the directory to `fpath` in `~/.zshrc` before completion is initialized.
If your shell configuration already calls `compinit`, add only the first line
before that call. Open a new zsh session after saving.

```zsh
fpath=("$HOME/.zsh/completions" $fpath)
autoload -Uz compinit
compinit
```

For fish:

```bash
mkdir -p ~/.config/fish/completions
glade completion fish > ~/.config/fish/completions/glade.fish
```

## Build and run from source

Use this path for Glade development or for trying the current repository state
before a release is cut.

Prerequisites:

- Go 1.27.5 or newer
- Git
- A C compiler with CGO enabled (CGO is on by default). Glade's Apex parser is a
  generated tree-sitter grammar that requires CGO; without it, `check`, `test`,
  and `parse` on project sources fail with an `APEXPARSECGO` error. Install
  Xcode Command Line Tools on macOS (`xcode-select --install`) or `build-essential`
  on Debian/Ubuntu (`sudo apt-get install build-essential`).

```bash
git clone https://github.com/glade-sh/glade.git
cd glade
CGO_ENABLED=1 go build -o bin/glade ./cmd/glade
./bin/glade version
```

After you initialize a project, check `parserOK` in the output of `doctor --json`. A successful build or version command
alone does not verify parser availability.

The binary from a source build comes without the bundled LWC toolchain. For
LWC previews, run `./bin/glade toolchain install --from .` from the checkout.
See the [LWC local shell guide](LWC_LOCAL_SHELL.md) for its Node dependencies.

Run the locally built binary against a Salesforce DX project. No Salesforce org login is
required for these local commands:

```bash
./bin/glade check --project path/to/sfdx-project --json
./bin/glade test --project path/to/sfdx-project --json
./bin/glade exec "System.debug('hello from source build');"
```

During development, run commands directly from source without creating a binary:

```bash
go run ./cmd/glade version
go run ./cmd/glade check --project path/to/sfdx-project
```

If you want `glade` on your `PATH`:

```bash
mkdir -p "$HOME/.local/bin"
install -m 0755 bin/glade ~/.local/bin/glade
export PATH="$HOME/.local/bin:$PATH"
glade version
```

## First project run

If you do not have a project ready, use the bundled sample. It writes a
three-class project and starts no server:

```bash
glade playground --example refinement-service --once --data-root glade-sample
cd glade-sample/workspaces/default
test -f glade.yml || glade init --project . --yes
glade doctor --project .
glade test --project . --class RefinementServiceTest --method createsAndLabelsFileRow --no-progress
```

Expected: doctor ends with `Ready.` and the test run ends with
`1 selected, 1 passed, 0 failed`. The [Get started page](https://glade.sh/get-started#no-project-handy)
explains each step and carries the same test through a failure, a fix, VS Code,
a breakpoint and CI.

For an existing Salesforce DX project, run parse, check and tests
without connecting to an org:

```bash
cd path/to/sfdx-project
glade init --project . --yes
glade config validate --project .
glade config show --project .
glade doctor --project .
glade check --project .
glade test --project . --json
```

The project source default, per-class metadata, LWC bundle version, and local
HTTP route version are independent. The supported window is Salesforce API
50.0–68.0 for Apex, LWC and Visualforce. Glade reports an advisory when it runs
an Apex declaration below 50.0 at 50.0. The LWC compiler accepts explicit bundle versions
49.0–68.0 and uses 58.0 semantics for 49.0–57.0. Keep the project's declared
Salesforce metadata when checking local results. Glade does not log in, deploy,
check hosted permissions or services, or replace final Salesforce validation.

### Run the bundled Refinement Service sample

These commands prepare a fresh managed Salesforce DX project and run anonymous
Apex and its named test from the project root.

```bash
GLADE_EXAMPLE_DIR="$(mktemp -d)"
glade playground --data-root "$GLADE_EXAMPLE_DIR/playground" --db "$GLADE_EXAMPLE_DIR/org.sqlite" --example refinement-service --once
cd "$GLADE_EXAMPLE_DIR/playground/workspaces/default"
test -f glade.yml || glade init --project . --yes
glade config validate --project .
glade doctor --project .
glade check --project .
glade exec --project . "$(cat anonymous.apex)"
glade test --project . --class RefinementServiceTest --method createsAndLabelsFileRow --json --no-progress
```

Doctor reports `Ready.`, the anonymous script logs `Refine 01 #F-100`, and
`RefinementServiceTest.createsAndLabelsFileRow` passes with one executed test.
For editor startup, configure the editor to run `glade lsp --project .` from
this project root. The command expects an LSP client on standard input and
output. See [LSP Wiring](EDITOR.md#lsp-wiring).

From a clean source checkout, [`scripts/smoke-install.sh`](../scripts/smoke-install.sh)
builds a release archive and checks this workflow in a temporary home. Pass a
local release distribution directory as its argument to reuse a built archive.

### Continue with your project

The optional examples below use the Glade Tools v0.2.10 registry. Its
performance and orgpackage archives install on v0.4.0 Linux amd64. The
v0.2.12 Linux amd64 executables exceed Glade’s 128 MiB limit per archive entry.

```bash
export GLADE_PLUGIN_REGISTRY_URL=https://github.com/glade-sh/glade-tools/releases/download/v0.2.10/index.json
glade plugins available
glade plugins install @glade/performance
glade performance scan --project . --json
```

Package capture needs the Salesforce CLI (`sf`) and an authenticated org
containing the package. Replace `packaging` and `pkg` with your target alias
and package namespace.

```bash
glade plugins install @glade/orgpackage
glade package capture --target-org packaging --namespace pkg --output .glade/packages/pkg.glade-package.json --config-snippet
```

`glade package capture` dispatches to `glade orgpackage capture` when the
`@glade/orgpackage` plugin is installed or linked. The short aliases
`performance` and `orgpackage` resolve to `@glade/performance` and
`@glade/orgpackage`. `@glade/compat` is maintainer-facing support tooling. The
default public registry is `https://plugins.glade.sh/index.json` and serves the
three first-party packages. Direct archives and local links remain available
for offline, private, and development use. The first-party plugin catalog,
local archive install path, and author contract are documented in
[PLUGINS.md](PLUGINS.md).

Set `test_class` to a test class in your project. Save its trace for the
performance plugin, and use an existing git ref for affected tests:

```bash
test_class=RefinementServiceTest
mkdir -p reports
glade test --project . --class "$test_class" --trace reports/slow-test-trace.json --json
glade test changed --project . --since origin/main --json --no-progress
glade performance scan --project . --trace reports/slow-test-trace.json > reports/glade-performance.md
```

See [CONFIG.md](CONFIG.md) for `glade.yml`, `glade init`, and config inspection.
See [LOCAL_TESTING.md](LOCAL_TESTING.md) for class/method filters,
dependency-selected test runs, and `glade test serve`. For when the test startup
cache is created, how it stays fresh, and how to recover from a bad cache, see
[TEST_STARTUP_CACHE.md](TEST_STARTUP_CACHE.md).
For a compact pilot handoff that covers VS Code, AI, CI, and report workflows,
see [TESTER_FIELD_GUIDE.md](TESTER_FIELD_GUIDE.md).

## Windows install

Not every release has Windows archives: they are published only when the release
passed its check on Windows. The [release page](https://github.com/glade-sh/glade/releases)
lists them as `glade_vX.Y.Z_windows_amd64.zip` and `glade_vX.Y.Z_windows_arm64.zip`.
For a release without them, the installer says so and changes nothing.

In PowerShell:

```powershell
irm https://glade.sh/install.ps1 | iex
```

The script needs no other tool; `gh` is optional and enables attestation
verification. It installs `glade.exe` to `%LOCALAPPDATA%\Programs\glade\bin`,
adds that folder to your user `PATH`, and installs the toolchain under
`%USERPROFILE%\.local\share\glade`. Restart open terminals and VS Code so
they see the new `PATH`.

It reads the same variables as the macOS and Linux installer
(`GLADE_VERSION`, `GLADE_INSTALL_DIR`, `GLADE_HOME`, `GLADE_DOWNLOAD_BASE`,
`GLADE_REQUIRE_PROVENANCE`), and `GLADE_NO_MODIFY_PATH=1` leaves `PATH` alone:

```powershell
$env:GLADE_VERSION = 'vX.Y.Z'; irm https://glade.sh/install.ps1 | iex; Remove-Item Env:GLADE_VERSION
```

The new version is checked and started before the old one is replaced. If the
download is damaged or incomplete, the installed version stays.

The installer lists the files and folders it creates in `.glade-install-record`,
in the program folder and in the toolchain folder. It does not replace a
`glade.exe`, `third_party`, `lwcruntime` or `editor` that it did not create: it
stops and names the file or folder. Files of yours in those folders are moved to
`kept-by-glade-install-*` in the toolchain folder during an update.

To remove Glade:

```powershell
$env:GLADE_UNINSTALL = '1'; irm https://glade.sh/install.ps1 | iex; Remove-Item Env:GLADE_UNINSTALL
```

If you installed with `GLADE_INSTALL_DIR` or `GLADE_HOME`, set them again first.
Uninstall removes the files that the installer wrote and the folders that are
empty afterwards. It keeps files that you added or changed. It removes the
`PATH` entry only if the installer added it. Downloaded add-ons, plugins and
settings stay in the toolchain folder.

You can also unpack a zip archive and run `glade.exe` from there. It uses the
toolchain in `share\glade` beside it.

Windows cannot overwrite a running program, so an update renames the old
`glade.exe` to `glade.exe.old-*`, and the next install removes it.

## Manual install

Download `SHA256SUMS.txt` and the platform archive
`glade_vX.Y.Z_<os>_<cpu>.tar.gz` from the [GitHub Releases page](https://github.com/glade-sh/glade/releases)
or the [downloads mirror](https://downloads.glade.sh/). On the mirror, use
`https://downloads.glade.sh/vX.Y.Z/<filename>`. Replace `vX.Y.Z` with the
published tag in both filenames and URLs. Use `darwin` for macOS or `linux`
for Linux. Choose `arm64` for Apple silicon or other ARM64 systems and
`amd64` for x86-64. The `glade-release-artifacts-*.tar.gz` file is a release
audit bundle. The platform archive contains the CLI and its bundled assets.

For a fresh install, run this after downloading both files to an empty
directory. For attestation verification, follow [Security verification](#security-verification)
before extracting. For an existing installation, use [Update](#update) so
managed assets are replaced together.

```bash
(
  set -e
  archive=glade_vX.Y.Z_linux_amd64.tar.gz
  LC_ALL=C awk -v wanted="$archive" '
    { name = $2; sub(/^\*/, "", name) }
    name == wanted || name == "./" wanted {
      n++
      if (NF != 2 || length($1) != 64 || $1 ~ /[^0-9a-fA-F]/ ||
          substr($0, 65, 2) !~ /^ [ *]$/ || substr($0, 67) != name) bad=1
      digest=tolower($1)
    }
    END { if (n != 1 || bad) exit 1; printf "%s  ./%s\n", digest, wanted }
  ' SHA256SUMS.txt > selected-checksum.txt || {
    echo "expected exactly one valid checksum entry for $archive" >&2
    exit 1
  }
  if command -v shasum >/dev/null 2>&1; then
    shasum -a 256 -c selected-checksum.txt
  else
    sha256sum -c selected-checksum.txt
  fi || exit 1
  tar -xzf "$archive"
  mkdir -p "$HOME/.local/bin" "$HOME/.local/share/glade"
  cp -R share/glade/. "$HOME/.local/share/glade/"
  install -m 0755 glade "$HOME/.local/bin/glade"
  "$HOME/.local/bin/glade" version
)
```

For a Windows archive, see [Windows install](#windows-install). See the [release asset list](../SECURITY.md#release-assets)
for the matching SBOM, Sigstore provenance bundle, and release approval files.

## CI usage

For hosted CI, use a pinned release with `gh` and
`GLADE_REQUIRE_PROVENANCE=1`. Follow the [CI guide](https://glade.sh/guide/workflows/ci)
for report and artifact steps. Replace `vX.Y.Z` with a release you reviewed:

```bash
curl -fsSL https://glade.sh/install.sh | env GLADE_VERSION=vX.Y.Z GLADE_REQUIRE_PROVENANCE=1 sh
```

To build from source in Linux CI, use a separate checkout and pin its ref.
This example assumes the Salesforce DX project is at the workspace root.
For LWC previews, see [LWC_LOCAL_SHELL.md](LWC_LOCAL_SHELL.md).

```yaml
- uses: actions/checkout@v4
  with:
    repository: glade-sh/glade
    ref: vX.Y.Z
    path: .glade-source
- uses: actions/setup-go@v5
  with:
    go-version-file: .glade-source/go.mod
- run: sudo apt-get update && sudo apt-get install -y build-essential
- name: Build Glade
  working-directory: .glade-source
  run: CGO_ENABLED=1 go build -o "$RUNNER_TEMP/glade" ./cmd/glade
- name: Check and test the Salesforce project
  run: |
    if [ ! -f glade.yml ]; then
      "$RUNNER_TEMP/glade" init --project . --yes
    fi
    "$RUNNER_TEMP/glade" check --project .
    "$RUNNER_TEMP/glade" test --project . --json
```

Build from the checkout rather than `go install ...@latest`: Glade's `go.mod`
replaces the parser dependency with its checked-in local module.

## Persistent local server

Use `--db` when the local Salesforce-shaped API server should keep org state
across restarts.

From your project root, save this fixture as `data/accounts.json`.

```json
{
  "objects": [
    {
      "name": "Account",
      "records": [
        {"fields": {"Name": {"kind": "string", "string": "Example Account"}}}
      ]
    }
  ]
}
```

Reset, seed, and inspect the local database before starting the server.

```bash
glade db reset --db .glade/refinement-local.sqlite --json
glade db seed --db .glade/refinement-local.sqlite --project . data/accounts.json --json
glade db inspect --db .glade/refinement-local.sqlite --json
glade db query --db .glade/refinement-local.sqlite --project . --json "SELECT Id, Name FROM Account"
glade db describe --db .glade/refinement-local.sqlite --project . --json Account
glade db export --db .glade/refinement-local.sqlite > refinement-export.json
glade server --db .glade/refinement-local.sqlite --project . --addr 127.0.0.1:8080
```

Private loopback requests first satisfy [owner authentication](#owner-credentials).
After authentication, the local API can use the default user when `Authorization`
is absent or accept a local bearer stub for user selection. On an exposed
listener, requests require the configured capability or a token issued by that
server. Use `X-GLADE-User-Id` only to select an existing local `User` record for
test requests. Direct REST DML uses that local user for system field stamping.
Tooling `executeAnonymous` still uses the VM's local default user context. Do not
expose `glade server` to untrusted networks without an authenticating reverse
proxy.

### Owner credentials

`glade dev lwc`, `glade dev vf`, `glade playground` and `glade db ui` print a
`Sign-in link`. Open it in a browser, or start the command with `--open`. The
link signs that browser in and works once. Starting the command again makes a
new link.

Private local listeners also print `Owner credentials` followed by the path to
an owner-only JSON file. A ready file also provides the path in
`credentialsFile`. Use it for scripts, for `glade server`, or for a second
browser: open the listener URL and sign in with username `glade` and the file's
`capability` as the password. Use the reported URL, which includes the bound
loopback IP and port. Starting the listener again generates a new credential.

Leave the server running. In a second terminal at the project root, set
`GLADE_CREDENTIALS` to the file path it printed. The helper uses `jq` to send
the capability to the origin recorded in that file.

```bash
GLADE_CREDENTIALS='/path/from/Owner credentials'
glade_curl() {
  local glade_route="$1"
  shift
  case "$glade_route" in /*) ;; *) return 2 ;; esac
  local glade_origin
  glade_origin="$(jq -er '.origin' "$GLADE_CREDENTIALS")" || return
  jq -er '"X-Glade-Capability: " + .capability' "$GLADE_CREDENTIALS" |
    curl --disable -fsS "$@" --no-location --noproxy '*' --header @- "${glade_origin}${glade_route}"
}
```

The running server exposes fixture and reset endpoints under the REST version
path. Use `POST /services/data/v65.0/glade/reset` for a full reset. These
examples reset data or selected platform state.

Use `glade_curl` from [Owner credentials](#owner-credentials).

```bash
glade_curl /services/data/v65.0/glade/reset/data -X POST
glade_curl '/services/data/v65.0/glade/reset?scope=users,limits,async' -X POST
```

Use `glade db inspect --db .glade/refinement-local.sqlite --json` before and
after mutating server requests to inspect the same database. Counts should change after successful mutations and
stay fixed after failed mutations.

Local listeners check the HTTP host and browser origin. A private network
listener also requires the configured `GLADE_SERVER_CAPABILITY` in
`X-Glade-Capability` or a token it issued. Set the capability before starting the
listener and use it to obtain a token. For a wildcard bind, set
`GLADE_SERVER_ALLOWED_HOSTS` to a comma-separated list of accepted hostnames.
For `glade server`, `--allow-public-demo` permits intentional public demos. Anyone
who can reach that listener can execute project code and read or change its data. Use
disposable data in an isolated environment. Treat the capability as a secret
and keep it out of URLs and preview code. Rendered preview code shares the
listener's origin with local APIs.

Lightning preview also requires a trusted temporary directory. If cache
creation fails, set `TMPDIR` to a directory
with secure ownership and permissions and adequate free space. Use a path
without `..` components for `TMPDIR` and test-daemon sockets.
The default test daemon also requires a trusted project and socket-directory
ancestry; move the project or temporary directory to a securely owned location
if daemon startup reports an insecure discovery directory.
On Unix, discovery checks that ancestors are owned by the current user or root
and rejects group- or world-writable directories unless they have the sticky
bit. The socket directory itself must be owned by the current user and cannot
be group- or world-writable. If optional daemon discovery is untrusted, `glade
test` runs locally instead of connecting; an explicit `--connect` reports an
error. This fallback does not authorize project toolchain discovery: the LWC
toolchain uses the installed user share or explicitly authorized roots, and
legacy project discovery requires `GLADE_ALLOW_PROJECT_TOOLCHAIN=1`. Protect
the user share and authorized roots from other users; Glade does not check their
ownership or ancestor permissions. See [LWC local shell](LWC_LOCAL_SHELL.md).

Cross-origin browser requests remain rejected even if they include the client
header. Issued tokens can be revoked through `POST /services/oauth2/revoke`
with a form-encoded `token` parameter or `GET /services/oauth2/revoke?token=…`.
Prefer POST because query parameters can be recorded in access logs. Set `GLADE_SERVER_TOKEN_TTL` to a positive
Go duration such as `30m` to expire newly issued tokens; by default they do not
expire by time. Invalid TTL settings prevent token issuance.

For a reverse proxy that terminates TLS or uses a different external port, set
`GLADE_SERVER_PROXY_ORIGINS` to a comma-separated list of exact external origins,
such as `https://preview.example.test,https://preview.example.test:8443`.
Configure the proxy to preserve the external `Host` header. The listener checks
browser origins against this list and does not trust `Forwarded` or
`X-Forwarded-*` headers for authorization. Allowlist only origins controlled by
the operator, and authenticate and restrict access at the proxy.

## Local Apex playground

Use `glade playground` for a local browser workbench with a file tree, Apex class
editor, execute-anonymous pane, cached results, logs, variables, limits, traces,
and org diff output.

```bash
glade playground --db .glade/playground/org.sqlite --addr 127.0.0.1:1789 --open
```

The playground stores scratch files under `.glade/playground/workspaces/default`
when no project is supplied. Pass `--examples` to include built-in example
projects for DML, SOQL, triggers, relationships, maps, and governor-limit
counters. Point the playground at an existing Salesforce DX project to edit that
project's supported files directly:

```bash
glade playground --examples --db .glade/playground/org.sqlite
```

```bash
glade playground --project . --db .glade/playground/org.sqlite
```

The foreground project runs as local source in the playground, even when its
Salesforce DX descriptor declares a package namespace. Managed package dependencies keep
their configured namespaces.

Use `--project-ref name=path` to add local Salesforce DX folders to the scratch
workspace's project selector without editing them in place. Loading a reference
copies supported `.cls`, `.trigger`, `.apex`, `.json`, `.xml`, `.yml`, and
`.yaml` files into the managed scratch workspace while preserving their relative
folder paths. Dot files and dot directories are skipped. The copied project is
treated as local source: the copied `sfdx-project.json` namespace is cleared and
top-level `glade.yml`/`glade.yaml` files are not imported. Built-in examples are
hidden when project references are supplied. If the folder has no
`anonymous.apex` or `seed.json`, the loader adds default scratch files. Only
`seed.json` is treated as playground data; other JSON files remain metadata:

```bash
glade playground --project-ref "Local Probe=../some-sfdx-project" --open
```

The playground binds to `127.0.0.1:1789` by default. The `--public` flag
enables public playground sessions. Use disposable data for a public demo.
A private playground can execute project Apex and update its selected local
database in persist mode.

## Homebrew

Homebrew distribution is not published yet. Use the one-line installer or a
manual release archive for now.

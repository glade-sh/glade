---
description: What Glade reads and runs on your computer, how to report a vulnerability and how to verify a download.
pageType: guide
canonicalTask: /guide/security-trust
---

<script setup>
import releaseManifest from '../../release-manifest.json'

const stable = releaseManifest.version
const verifiedVersion = 'v0.3.16'
const authorityUrl = `https://github.com/glade-sh/glade/releases/download/${stable}/salesforce-release-authority.json`
const releaseUrl = `https://github.com/glade-sh/glade/releases/tag/${stable}`
</script>

# Security

Glade is a local program. No Salesforce login is needed to check, test, parse or run Apex locally.

## At a glance

| Question | Answer |
| --- | --- |
| Does project source leave the machine? | Not through the base local commands: `check`, `test`, `parse`, `exec`, SOQL, DML, and the local API paths send no project source to a hosted Glade service. Source can leave through things you add or run: a plugin, `sf` org access, or an AI assistant with its own provider settings. |
| When is network access used? | When you ask for it. `glade update` prints the install command. It runs its built-in installer, which downloads the release from `downloads.glade.sh`, only when `GLADE_UPDATE_ALLOW_SHELL=1` is set. `glade plugins install` fetches the plugin registry index over HTTPS (`plugins.glade.sh` by default, or the `--registry` URL), or downloads an archive from a URL you give it. Installing the LWC toolchain also uses the network. `glade db import sf` talks to your org through `sf`. The release verifier below downloads from `downloads.glade.sh` and GitHub. |
| What files are written? | Project state under `.glade/`, including caches under `.glade/test/` and `.glade/semantic/`. Also `glade.yml`, SQLite databases named by `--db`, plugin files, editor integration files, and LWC toolchain data under the OS user data directory. `glade playground` writes its managed workspace and a result cache under its data root (`.glade/playground` by default). `glade update` installs into the directory of the running binary. See [Local storage](#local-storage). |
| What changes when a plugin is installed? | Glade stores an executable and adds its commands. When you run one, it runs as the current OS user. It receives only `HOME`, `PATH`, temp-directory and Windows system variables, and `GLADE_*` variables. Glade does not sandbox it. In CI, installing a community or unlisted plugin needs `--yes` or a lock file. The registry index is not separately signed. See [Plugins](#plugins). |
| Which workflows connect to an org? | `glade db import sf` runs the `sf` CLI against the org you pick with `--target-org`. `glade package capture` needs the separately installed `@glade/orgpackage` plugin and a target org. `glade org` commands manage a local org on `127.0.0.1` by default. They do not connect to Salesforce. Check, test, parse, and exec need no org login. |

AI assistants are separate from Glade; their own provider and sharing settings apply. Local test isolation is not an operating-system sandbox.

<span id="report-a-vulnerability"></span>

## Report a vulnerability privately

Use GitHub private vulnerability reporting for the
[Glade repository](https://github.com/glade-sh/glade/security/advisories/new)
or the [Glade Tools repository](https://github.com/glade-sh/glade-tools/security/advisories/new). If GitHub is unavailable, email <span v-html="'<!--email_off--><a href=&quot;mailto:security@glade.sh&quot;>security@glade.sh</a><!--/email_off-->'"></span>. Include the Glade version, OS and
architecture, exact command, and the smallest reproduction you can share.
Do not put vulnerability details, credentials, customer records, or private
source in public issues. See the [security policy](https://github.com/glade-sh/glade/blob/main/SECURITY.md)
for reporting details.

<span id="ci-gates"></span>

## Interpret CI evidence

| Gate | What it checks |
| --- | --- |
| [OpenSSF Scorecard](https://scorecard.dev/viewer/?uri=github.com/glade-sh/glade) | Published repository-posture results. |
| govulncheck | Reachable Go vulnerabilities in modules and the Go standard library. |
| CodeQL | Go security-extended scans with reviewed query exclusions. Pull requests run only the fast profile, aggregated by Required CI. Full scans run weekly and on release tags. Analysis is capped at 300 seconds (240 seconds for queries): a timeout warns; errors and unsuppressed alerts fail. |
| gosec | Go source-pattern findings uploaded as SARIF. |
| npm audit | High-severity production dependency findings in packaged JavaScript. |
| Dependency Review | Pull requests that add vulnerable dependencies. |

A green upload is not an absence of findings. `gosec` results are uploaded with `-no-fail` while the existing baseline is triaged; new high-severity findings should be fixed or documented before release. A posture score or a dependency inventory is not proof that something is exploitable.

## Release proof

Open the [GitHub Release](https://github.com/glade-sh/glade/releases) for the
version you plan to use. Pick the platform archive that matches your OS and
CPU. For example, `darwin_arm64` is for Apple silicon and `linux_amd64` is for
64-bit x86 Linux. The audit archive contains release records. Install Glade
from the platform archive.

1. Verify the platform archive against its entry in `SHA256SUMS.txt` before
   extraction. Stop if verification fails.
2. When `SHA256SUMS.txt` includes an SBOM entry, verify the checksum of
   `<archive>.sbom.json` before reviewing the Go and bundled JavaScript
   inventory. For older releases with archive-only checksums, use the verified
   CycloneDX predicate in step 3 as the inventory. Check the binary's
   `go version -m` output for its embedded source revision when reviewing a
   trusted binary.
3. Verify the archive's build provenance and CycloneDX attestation against the
   release tag and Glade's release workflow. The build provenance identifies
   the source and workflow. The CycloneDX attestation verifies the origin of
   the inventory. Review the inventory itself for dependency questions.
4. Read `required-ci-attestation.json` and `salesforce-release-authority.json` to
   find the CI and Salesforce checks for that tagged commit.

### Release assets

- Platform archives for macOS and Linux, each with a `.sha256` file.
- `SHA256SUMS.txt` with SHA-256 entries for the published files. The current
  GitHub Release inventory includes the audit bundle. The pinned mirror
  inventory covers versioned download files. Older lists cover platform
  archives only.
- `release-manifest.json`, platform manifests, and `index.json`.
- A CycloneDX software bill of materials (SBOM) for each platform archive.
- Build provenance and CycloneDX attestations in GitHub.
- `required-ci-attestation.json` and `salesforce-release-authority.json`.
- The release audit archive, `glade-release-artifacts-vX.Y.Z.tar.gz`.
- A per-archive `.sigstore.json` build provenance bundle where listed under
  Assets. v0.3.15 predates these bundles. The CycloneDX attestation can still be
  checked through GitHub.

The release workflow checks CI for the exact tagged commit and verifies each
platform archive's attestations before publishing it.

### Verify a download

The helper below checks the current stable download. Install the tools listed
above. If GitHub CLI needs to fetch attestations and asks you to sign in, run
`gh auth login` first. The script keeps the downloaded files for inspection and
stops at the first failed check. It leaves the archive untouched.

<details>
<summary>Show the verification script</summary>

<!-- release-verifier:start -->
```sh
#!/bin/sh
# Verify one macOS/Linux release archive (the latest stable one, or a pinned
# vX.Y.Z or vX.Y.Z-preview.N given as the only argument) without extracting or running it.
# Dependencies: curl, jq, gh, awk, mktemp, uname, and either shasum or
# sha256sum. Leaves downloads for inspection.
set -eu

fail() {
	printf 'Glade verification stopped: %s\n' "$*" >&2
	exit 1
}

requested=latest
if [ "$#" -gt 1 ]; then
	fail 'usage: verify-release-download.sh [vMAJOR.MINOR.PATCH|vMAJOR.MINOR.PATCH-preview.N]'
elif [ "$#" -eq 1 ]; then
	requested="$1"
	case "$requested" in
		v[0-9]*.[0-9]*.[0-9]*) ;;
		*) fail 'usage: verify-release-download.sh [vMAJOR.MINOR.PATCH|vMAJOR.MINOR.PATCH-preview.N]' ;;
	esac
	printf '%s\n' "$requested" | grep -Eq '^v[0-9]+\.[0-9]+\.[0-9]+(-preview\.[1-9][0-9]*)?$' \
		|| fail 'usage: verify-release-download.sh [vMAJOR.MINOR.PATCH|vMAJOR.MINOR.PATCH-preview.N]'
fi

for tool in curl jq gh awk mktemp uname; do
	command -v "$tool" >/dev/null 2>&1 || fail "required tool not found: $tool"
done

if command -v shasum >/dev/null 2>&1; then
	checksum_tool=shasum
elif command -v sha256sum >/dev/null 2>&1; then
	checksum_tool=sha256sum
else
	fail 'install shasum or sha256sum before continuing'
fi

case "$(uname -s)" in
	Darwin) os=darwin ;;
	Linux) os=linux ;;
	*) fail 'this helper supports the published macOS and Linux archives only' ;;
esac

case "$(uname -m)" in
	arm64 | aarch64) arch=arm64 ;;
	x86_64 | amd64) arch=amd64 ;;
	*) fail 'unsupported architecture' ;;
esac

workdir="$(mktemp -d "${TMPDIR:-/tmp}/glade-verify.XXXXXXXX")" || fail 'cannot create an isolated download directory'
printf 'Downloads retained in: %s\n' "$workdir"
cd "$workdir" || fail 'cannot enter download directory'

try_fetch() {
	url="$1" output="$2" deadline="$3"
	shift 3
	curl --proto '=https' --proto-redir '=https' --tlsv1.2 \
		--fail --show-error --silent --location --connect-timeout 10 \
		--max-time "$deadline" "$@" --output "$output" "$url"
}

fetch() {
	try_fetch "$@" || fail "download failed: $1"
}

fetch "https://downloads.glade.sh/${requested}/release-manifest.json" manifest.json 60
version="$(jq -er '.version | select(type == "string") | select(test("^v[0-9]+\\.[0-9]+\\.[0-9]+(-preview\\.[1-9][0-9]*)?$"))' manifest.json)" \
	|| fail 'manifest must contain a vMAJOR.MINOR.PATCH or vMAJOR.MINOR.PATCH-preview.N version'
[ "$requested" = latest ] || [ "$version" = "$requested" ] || fail 'manifest version does not match the requested version'
channel="$(jq -r '.channel // "stable"' manifest.json)"
case "$version" in
	*-preview.*) [ "$channel" = preview ] || fail 'preview version in a non-preview manifest' ;;
	*) [ "$channel" = stable ] || fail 'stable version in a non-stable manifest' ;;
esac
archive="glade_${version}_${os}_${arch}.tar.gz"
base="https://downloads.glade.sh/${version}"

fetch "${base}/${archive}" "$archive" 900 --retry 3
fetch "${base}/SHA256SUMS.txt" SHA256SUMS.txt 60
LC_ALL=C awk -v wanted="$archive" '
	{
		name = $2
		sub(/^\*/, "", name)
	}
	name == wanted || name == "./" wanted {
		n++
		if (NF != 2 || length($1) != 64 || $1 ~ /[^0-9a-fA-F]/ ||
		    substr($0, 65, 2) !~ /^ [ *]$/ || substr($0, 67) != name) bad=1
		digest=tolower($1)
	}
	END { if (n != 1 || bad) exit 1; printf "%s  ./%s\n", digest, wanted }
' SHA256SUMS.txt >selected-checksum.txt \
	|| fail 'expected exactly one valid checksum entry for this archive'

if [ "$checksum_tool" = shasum ]; then
	shasum -a 256 -c selected-checksum.txt \
		|| fail 'checksum mismatch; do not extract or run the archive'
else
	sha256sum -c selected-checksum.txt \
		|| fail 'checksum mismatch; do not extract or run the archive'
fi

# Use the public API for the separate CycloneDX attestation and for
# provenance on releases that predate the bundled provenance asset.
public_attestation() {
	predicate="$1"
	bundle="$2"
	IFS=' ' read -r digest _ < selected-checksum.txt || return 1
	try_fetch "https://api.github.com/repos/glade-sh/glade/attestations/sha256:$digest?predicate_type=$predicate&per_page=100" attestation-response.json 60 \
		-H 'Accept: application/vnd.github+json' -H 'X-GitHub-Api-Version: 2022-11-28' || return 1
	jq -cer '.attestations[] |
		if (.bundle | type) == "object" then .bundle
		elif (.bundle_url | type) == "string" and (.bundle_url | test("^https://[^\\r\\n]+$"))
		then .bundle_url else error("invalid attestation") end' attestation-response.json > bundle-parts.txt || return 1
	: > "$bundle"
	while IFS= read -r part; do
		case "$part" in
			https://*)
				try_fetch "$part" bundle-part.json 60 || return 1
				jq -ce 'objects' bundle-part.json >> "$bundle" || return 1
				;;
			*) printf '%s\n' "$part" >> "$bundle" || return 1 ;;
		esac
	done < bundle-parts.txt
	[ -s "$bundle" ]
}

require_github_login() {
	gh auth status --hostname github.com >/dev/null 2>&1 ||
		fail "could not fetch public $1 attestations; run gh auth login and retry"
}

export GH_HOST=github.com GH_TELEMETRY=false GH_NO_UPDATE_NOTIFIER=1
provenance_bundle="$archive.sigstore.json"
set --
if try_fetch "${base}/${provenance_bundle}" "$provenance_bundle" 60 2>/dev/null ||
	try_fetch "https://github.com/glade-sh/glade/releases/download/${version}/${provenance_bundle}" "$provenance_bundle" 60 2>/dev/null; then
	set -- --bundle "$provenance_bundle"
elif public_attestation 'https%3A%2F%2Fslsa.dev%2Fprovenance%2Fv1' provenance.jsonl; then
	set -- --bundle provenance.jsonl
else
	require_github_login provenance
fi
gh attestation verify "$archive" -R glade-sh/glade "$@" \
	--signer-workflow glade-sh/glade/.github/workflows/release.yml \
	--source-ref "refs/tags/${version}" \
	|| fail 'provenance verification failed; do not extract or run the archive'

set --
if public_attestation 'https%3A%2F%2Fcyclonedx.org%2Fbom' sbom.jsonl; then
	set -- --bundle sbom.jsonl
else
	require_github_login SBOM
fi
gh attestation verify "$archive" -R glade-sh/glade "$@" \
	--signer-workflow glade-sh/glade/.github/workflows/release.yml \
	--source-ref "refs/tags/${version}" \
	--predicate-type https://cyclonedx.org/bom \
	|| fail 'CycloneDX attestation verification failed; do not extract or run the archive'

printf '\nDownload verification completed for %s.\nArchive: %s/%s\nNot extracted, installed, or executed.\n' \
	"$version" "$workdir" "$archive"
```
<!-- release-verifier:end -->

</details>

### Historical example

The v0.2.15 binaries embed commit `82b8495972715a27aec8f864bc4ab39e7fa03974`
with `vcs.modified=false`.

**Inventory scope:** the published v0.2.15 per-archive SBOMs inventory 128–129
packaged components: 32–33 Go modules and 96 LWC/Babel or VSIX npm
dependencies. The macOS archives contain 33 Go modules; the Linux archives
contain 32. The extension includes dependency notices and an inventory bound
to its bundle hash.
The archive also includes notices for the Go distribution, linked Go modules,
and the vendored Apex parser.

## What releases were checked with {#release-checks}

Each result applies only to the release named in it. Keep a Salesforce
validation gate for your project.

### Current stable release

**Stable download: Glade {{ releaseManifest.version }}.** See the
<a :href="authorityUrl">release authority</a> for the tagged commit and
its checks, or read the <a :href="releaseUrl">release notes</a>.

### Historical Salesforce validation {#verified-example}

**{{ verifiedVersion }}** passed 477 of 477 required checks, including 412 compiler, 53 runtime, and 12 lifecycle checks.
The [Salesforce Correctness run](https://github.com/glade-sh/glade-tools/actions/runs/45769809160/attempts/1)
records those totals in `salesforce-correctness-evidence`.
These are Salesforce-run release checks for that version.

The full CodeQL scan for v0.3.16 did not finish, so its results were not
uploaded. Required CI, the Security workflow, and the Salesforce Correctness
check passed on the release commit.

### Earlier releases

Historical evidence.

| Release | What was checked | Published evidence |
| --- | --- | --- |
| v0.3.15 | 477 of 477 required checks, including 412 compiler, 53 runtime, and 12 lifecycle checks | [Release authority](https://github.com/glade-sh/glade/releases/download/v0.3.15/salesforce-release-authority.json) and [Salesforce Correctness run](https://github.com/glade-sh/glade-tools/actions/runs/45454112936/attempts/1) |
| v0.2.15 | 475 of 475 required Salesforce checks (410 compiler, 53 runtime, 12 lifecycle). The release also published checksums, SBOMs, and attestations. | [Salesforce authority](https://downloads.glade.sh/v0.2.15/salesforce-release-authority.json) and [release assets](https://github.com/glade-sh/glade/releases/tag/v0.2.15) |
| v0.2.14 | Release checks for the tagged Glade and Glade Tools commits. | [Release assets](https://github.com/glade-sh/glade/releases/tag/v0.2.14) |
| v0.2.13 | Checksums and attestations for the published archives. | [Release assets](https://github.com/glade-sh/glade/releases/tag/v0.2.13) |
| v0.2.12 | 475 of 475 Salesforce checks passed for the tag. | [Tagged validation](https://github.com/glade-sh/glade/blob/v0.2.12/docs/PRIVATE_CORPUS_ASSURANCE.md#tagged-v0212-product-validation) |
| v0.2.11 | Published support snapshot for 184 required surfaces. | [Historical report](https://github.com/glade-sh/glade/blob/v0.2.11/docs/PRIVATE_CORPUS_ASSURANCE.md) |

## Plugins

Plugins are executables. They run as the current OS user with a minimal environment.
Review a plugin's source before installing or linking it, pin plugin versions in CI
with a lock file, and treat `glade plugins link --exec <path>` as immediate trust in
that executable. The registry index is fetched over HTTPS but is not separately signed.

## Local storage

Glade writes project state under `.glade/`, including private caches under `.glade/test/` and `.glade/semantic/`, plus `glade.yml`, the SQLite databases you name with `--db`, plugin files, editor integration files, and LWC toolchain data under your user data directory.

## Review links

- [Security policy](https://github.com/glade-sh/glade/blob/main/SECURITY.md)
- [Security & trust repo note](https://github.com/glade-sh/glade/blob/main/docs/SECURITY_TRUST.md)
- [Install options](/guide/installation)
- [Release runbook](/maintainer/release)

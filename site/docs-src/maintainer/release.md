---
description: The steps and checks for cutting and publishing a Glade release.
pageType: contributor
canonicalTask: /maintainer/release
---

# Release runbook

Run the local product gate from a clean checkout of the candidate. The
distribution build rejects tracked and untracked changes so the binary embeds
clean Git revision metadata.

```bash
npm ci --prefix site
npm ci --prefix third_party/lwc
scripts/release-check.sh
```

Install both lockfile-pinned dependency sets before the long gate. The site
proof needs the VitePress toolchain. LWC integration tests need the checked
compiler/runtime toolchain; the release summary rejects dependency-missing
skips instead of accepting incomplete proof.

That command is the local gate. It checks Go, the site, the installer, the
release manifest, and smoke coverage.

The gate runs, in order:

1. `git diff --check`
2. `npm run release:check --prefix site`
3. `scripts/ci-go-test.sh local-release`
4. `scripts/smoke.sh`

The site command runs `verify`, `test:unit`, and `build:site` exactly once,
rejects source changes during the run, and writes
`site/.vitepress/release-check.json`. For a fast site-only loop, use
`npm test`; when changing the release orchestrator, use
`npm run test:release`; use `npm run release:check` for the source and build
proof. Built-output checks, rendered-site browser tests, and preview smoke are
separate checks in the CI site job. Run them locally using the
[site README](https://github.com/glade-sh/glade/blob/main/site/README.md#checks-and-release-proof).

The Go phase checks one authoritative package inventory and writes raw events
plus a validated `package-summary.json` for every lane under
`ci-artifacts/local-release/`. Lanes run one at a time for predictable memory
use; `LOCAL_GO_TEST_JOBS` does not make them overlap.

Measure the unchanged gate when comparing resource use:

```bash
scripts/perf-release-check.sh \
  --label release-check-warm \
  --cache-mode warm \
  --output $TMPDIR/glade-release-check-warm \
  -- scripts/release-check.sh
```

The wrapper writes `release-check.json` with timing, maximum RSS, file I/O,
toolchain, commit, command, and caller-declared cache mode. It neither clears
nor primes caches and is not a gate. Keep measurement output outside the
repository. `scripts/release-check.sh` remains the correctness authority.

## Product release

1. Add the `vX.Y.Z` section to `docs/RELEASE_NOTES.md` and check its body with
   `scripts/release-notes.sh vX.Y.Z` before freezing the release commit.
2. Commit the intended changes and run `scripts/release-check.sh` from a clean
   checkout. Read the `Browser`, `Race` and `Security` results for the
   candidate, review the CodeQL waivers, and note an incomplete CodeQL scan in
   the release notes.
3. Merge to `main` and freeze the exact product and `glade-tools` commit pair.
   Wait for the product's main-push `Required CI` and the trusted
   `Salesforce Correctness` check for that pair. PR and manual CI runs do not
   qualify.
4. Run `bash scripts/release-preflight.sh "$GLADE_SHA" "$TOOLS_SHA"`. Create the
   annotated `vX.Y.Z` tag at that product SHA with exactly one
   `Glade-Tools-SHA: <full-lowercase-tools-sha>` trailer, then push it.
5. Let the Release workflow build archives, verify their parser and
   attestations, and publish the GitHub Release. Check the body for real blank
   lines, not literal `\n`.
6. Let the workflow's `distribute` job publish `downloads.glade.sh` after the
   GitHub Release. It creates each `vX.Y.Z/**` product object with a
   conditional create, reads it back and verifies its bytes and SHA-256
   against the GitHub Release bundle. It needs the `CLOUDFLARE_API_TOKEN`
   secret and fails naming it when absent. For an already published tag,
   dispatch the workflow from `main` with `distribute_only=true`; the mode
   refuses any other ref so the Cloudflare secret only reaches `main`'s
   publisher.
7. Mutable pointers move last: `index.json` and `latest/release-manifest.json`
   change only after every versioned product object verifies.
8. The same job then triggers the `glade-site` Pages deploy hook
   (`CF_PAGES_DEPLOY_HOOK` secret), waits up to 15 minutes for
   `https://glade.sh/site-build.json` to report the version, and runs the
   postdeploy smoke against the deployed `main` commit. Then run
   `bash scripts/release-distribution-check.sh vX.Y.Z`. It verifies the channel,
   site release, and both default and pinned installs in isolated projects.
9. Check the update path. In an isolated `GLADE_HOME`, install the prior version with `GLADE_VERSION=<previous>` and the installer. Run `GLADE_UPDATE_ALLOW_SHELL=1 glade update`, then run `glade version` and confirm it reports `vX.Y.Z`.

Use the [distribution workflow](https://github.com/glade-sh/glade/blob/main/docs/DISTRIBUTION_WORKFLOW.md)
for exact tagging, publication, and installation commands. Archive checks require
`glade doctor --json` to report `"parserOK": true`; the completion check also
requires a full `Ready.` result after initializing each isolated project.

GitHub product and plugin release assets and notes are immutable on rerun.
If an artifact or note is wrong after publication, cut a corrected new version;
do not overwrite the release or an object under its versioned prefix.
Do not move a pushed tag or create a trigger commit to repair missing authority.

Use this shape when setting installer environment variables:

```bash
curl -fsSL https://glade.sh/install.sh | env GLADE_INSTALL_DIR="$tmp/bin" GLADE_HOME="$tmp/home" sh
```

Putting `GLADE_*` before `curl` sets it only for `curl`; the installer runs on
the right side of the pipe.

## Plugin release

Cut first-party plugin archives from `glade-tools`. Keep plugin artifacts on the
plugin registry lane. Keep product release assets on the product download lane.

```bash
go run ./cmd/glade-plugin-compat manifest --json
scripts/build-plugin-archives.sh X.Y.Z
```

Run the tools release check before cutting a coordinated plugin tag:

```bash
(cd ../glade-tools && scripts/release-check.sh)
```

Create every versioned plugin archive and checksum with the same conditional
create/no-clobber rule, then read it back and verify its bytes and SHA-256.
Update the mutable plugin `index.json` last, then check:

```bash
curl -fsSL https://plugins.glade.sh/index.json
GLADE_HOME="$(mktemp -d)" GLADE_PLUGIN_REGISTRY_URL="https://plugins.glade.sh/index.json" glade plugins available
```

## Docs release

The docs site is the single public docs surface. User docs live under
`/guide/...`. Maintainer docs live under `/maintainer/...`.

The site build writes `release-manifest.json` from the live
`https://downloads.glade.sh/latest/release-manifest.json` before VitePress
runs, so the site shows the stable download channel at build time. After the
stable download pointer moves, the release workflow's `distribute` job rebuilds
the site through the Pages deploy hook and smoke-tests it. `npm run
release:sync` writes the same file for a local preview.

Cloudflare Pages project `glade-site` publishes from product `main`. After a
release, the `distribute` job redeploys it and runs the smoke below. The manual
Pages "Retry deployment" and the `wrangler pages deploy` below are fallbacks for
when that job cannot run. For a manual deployment, run this and the following
smoke command from `site/` in the checkout of the commit being deployed:

```bash
(
set -e
npm ci
git -C .. fetch origin main
release_sha="$(git -C .. rev-parse HEAD)"
test "$release_sha" = "$(git -C .. rev-parse origin/main)"
test -z "$(git -C .. status --porcelain --untracked-files=all)"
CF_PAGES_COMMIT_SHA="$release_sha" npm run build
npx --yes wrangler pages deploy .vitepress/dist --project-name glade-site --branch main \
  --commit-hash "$release_sha" --commit-dirty=false
)
```

The deployment is not accepted until the blocking post-deploy reconciliation
passes. It checks the exact commit, stable manifest, GitHub latest release,
checksums, advertised archives, installer, search, canonical routes, redirects,
registry, sitemap, and malformed copy tokens:

```bash
expected_sha="$(git -C .. rev-parse HEAD)"
npm run smoke:postdeploy -- --base-url https://glade.sh --expected-commit "$expected_sha"
```

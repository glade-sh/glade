# Release policy

Glade releases are tagged as `vMAJOR.MINOR.PATCH`. The release workflow builds
platform archives, CycloneDX SBOMs, and `SHA256SUMS.txt` from the tagged
source. A candidate can also be published first as a preview, tagged
`vMAJOR.MINOR.PATCH-preview.N` (N starts at 1); see
[Release channels](#release-channels).

## Release channels

| Channel | Tag | GitHub Release | `downloads.glade.sh` | Default install |
| --- | --- | --- | --- | --- |
| stable | `vX.Y.Z` | latest release | version directory, `latest/`, index `.latest` | yes |
| preview | `vX.Y.Z-preview.N` | marked prerelease, never latest | version directory and an index row with `"channel": "preview"` only | no |

A preview runs the same Release workflow, with the same `Required CI`,
Salesforce correctness, `Glade-Tools-SHA` tag trailer, provenance and SBOM
checks as a stable release. It differs only in what it publishes. It does not
touch `latest/release-manifest.json` or the index's `.latest`, so
`install.sh` without options, `glade update` on a stable build, and the GitHub
`releases/latest` fallback keep resolving the latest stable release. Previews
sort below their release (`v0.4.3-preview.2` is older than `v0.4.3`).

Previews are opt-in: `install.sh --channel preview` installs the newest one (or the latest stable,
once a stable at or above that preview's version exists) and
`install.sh --version vX.Y.Z-preview.N` installs a specific one.

### When a preview may be cut

Cut a preview from a commit on `main` when all of these hold:

- the release precheck passes on the exact commit;
- the selected tests for the release's changes pass;
- the tier S checks pass; and
- a Fable review of the change set has no open blocking finding.

A preview is not a release candidate by itself. It exists so testers can run
the exact bits before the slower gates finish. Any change, however small,
needs a new preview number on a new commit.

### Promotion

A preview is promoted to stable when the full run and the full corpus gate pass
on the preview's exact commit. Promotion tags that same commit as `vX.Y.Z`; it
does not rebuild from a different commit and it does not move or delete the
preview tag. Use `scripts/release-promote.sh`
(see [DISTRIBUTION_WORKFLOW.md](DISTRIBUTION_WORKFLOW.md#preview-releases-and-promotion)).
If either gate fails, or any commit is needed, fix on `main` and cut the next
preview. The `vX.Y.Z` release notes must be in the previewed commit, because
promotion adds no commit.

## Release gate

A release can be promoted when:

- The tagged commit has an exact-SHA successful `Required CI` authority from a
  push to `main`; PR and manual CI runs do not qualify.
  A squash-merged commit also qualifies by tree equality when an operator sets
  `REQUIRED_CI_ALLOW_TREE_ATTESTATION=1` for `scripts/verify-required-ci.sh`
  (it calls `scripts/ci-verify-pr-tree.sh`). The merged pull request must have a
  successful `Required CI` run on its head commit. That run's `ci-tree` receipt
  must name the run, attempt and pull request. The named checkout must be a
  merge commit whose second parent is the pull request head and whose git tree
  equals the tree of the tagged commit. Any mismatch, missing receipt or API
  error is a refusal. The receipt is written by the PR workflow itself, so it
  is not proof against a writer who edits the workflow; branch protection and
  review cover that case. The default release gate does not use this path.
- The tagged commit has exactly one successful `Salesforce Correctness` check
  from the trusted GitHub App and the check binds the exact `glade-tools` commit.
- `scripts/release-check.sh` passes.
- Release archives pass `glade doctor --json` with `"parserOK": true` and an
  extracted-binary parser smoke. The build requires a clean Git worktree.
- Every platform archive has verified provenance and CycloneDX attestations.
- Public support docs describe the current command surface and unsupported
  boundaries.

Each version's release notes state which real-project checks its candidate
passed. The gate requires zero failures apart from the known issues listed
there.

The local gate runs site verification, unit tests, and the production build
exactly once, then validates the checked Go package inventory through
memory-safe release lanes. Raw lane events and each validated
`package-summary.json` are written under `ci-artifacts/local-release/`. The
lanes run one at a time; `LOCAL_GO_TEST_JOBS` does not make them overlap.
The local gate then runs both DataWeave qualifications with isolated homes,
first with the optional toolchain absent and then with the native helper
installed. These checks write evidence under `ci-artifacts/dataweave/`.

The fast CodeQL profile in Security warns when its analysis budget expires, so
its success is not proof of a complete scan. The release workflow requires a
full-profile scan job of the tagged SHA to succeed before publication. A full-scan
timeout stays a warning and a known issue (the v0.3.2 to v0.3.4 tag scans all stopped
at 23 of 25 queries), so the gate fails only on findings or errors. The full
profile skips five queries the fast PR scan runs (ReflectedXss,
BadRedirectCheck, OpenUrlRedirect, UncontrolledAllocationSize, StringBreak), so
their alerts gate nothing now that CodeQL is outside `Required CI`. The waiver
list in [CODEQL.md](CODEQL.md#release-budget) is reviewed for every release.

The local gate does not include the built-site, rendered-site browser, or preview
smoke checks. Run those as described in [site/README.md](../site/README.md);
they are also part of the CI site job. `Ready.` is a project-level doctor result,
checked separately after installation and `glade init`.

## Release gate labels

Use these labels narrowly. They are claims about checked gates from the current
source tree, not broad promises that every Salesforce behavior is implemented.

- `release-ready`: product tests, smoke, install docs, and parser-capable
  release artifacts are current.
- `server-ready`: the local API server product smoke and focused server tests
  pass from source.
- `local-test-ready`: `glade test` product JSON/JUnit output and focused
  runtime tests pass from source.

## Salesforce API versions

The supported window is Salesforce API 50.0-68.0 for Apex, LWC and Visualforce.
This has limits:

- LWC bundles at 50.0–57.0 are compiled with 58.0 compiler semantics. Native
  captures establish which of these bundles Salesforce admits, not how they run.
- Generated support reports are built from the 62.0–68.0 release inventory.
- A supported version is not full Salesforce parity. Feature rows and
  [known issues](KNOWN-ISSUES.md) state what is covered.

Apex source API below 50.0, including legacy 24.0, 29.0, 36.0, 39.0, and 40.0
behavior, is unsupported. The loader preserves well-formed historical declarations
from 50.0 onward. Earlier declarations receive an advisory and run at 50.0, with a
few captured exceptions in which a saved class keeps the behavior of its own
version, such as reading a field that was not queried below 44.0. They are listed
in the release notes and do not make those versions supported.
Malformed and future source versions fail explicitly.

The ordinary REST versions are 60.0, 65.0, 66.0, 67.0, and 68.0. The project
source and local HTTP server both default to 65.0. Apex tests use REST 68.0
by default, independently of source API. Individual routes also admit the
versions covered by their native captures. The native Apex SOAP and Tooling
Execute Anonymous GET routes admit API 38.0 through 68.0, and Tooling POST
admits 65.0 through 68.0. Legacy SOAP has its own routing rules.
CLI `glade exec` uses the project source version.
Admission or preservation alone does not establish supported behavior.

Source version, HTTP endpoint version, org profile, and LWC bundle metadata are
independent. An endpoint version never changes source semantics. Explicit LWC
bundle `apiVersion` values must be whole versions from 49.0 through 68.0.
Bundles at 49.0–57.0 use 58.0 compiler semantics; 49.0 is accepted but sits
outside the supported window. Unversioned bundles use the
compiler default of 68.0. Module availability follows the effective version.

The opt-in DataWeave runtime covers CSV input, typed Apex record output and
result accessors in local tests with the separately installed Go engine. Native observations
vary callers and script resources independently at APIs 50.0, 62.0, 63.0 and 68.0.
The script resource's API version selects DataWeave language level 2.5 through
API 61.0, 2.8 at API 62.0, and 2.9 from API 63.0. Unversioned local resources use 2.9. The local tests cover the admitted syntax and transform fixtures across that range.
A loaded package can expose a DataWeave script to another namespace with
`isGlobal`. The [DataWeave evidence](native-evidence/dataweave_api_window/native-run.md)
records the tested invocation and visibility rules. Local Slack support covers project Apex
test harness dispatch and the [loopback Slack preview](https://glade.sh/guide/local-api-server#preview-an-apex-slack-app).
Hosted services remain outside the local runtime contract.

ConnectApi supports local Account, Case, and Opportunity feeds with the typed and plain-text
`ChatterFeeds.postFeedElement` overloads, `getFeedElement`, and the
three-argument `getFeedElementsFromFeed` call with `FeedType.Record`. Its input and
output classes and enums carry the
shape a Salesforce org reports at API 62.0 and 67.0: typed properties, superclasses,
null defaults, and member version ranges. A typed Account post can persist
text and User mention segments and retrieve them after a reload. The preview
also supports plain-text
`postCommentToFeedElement(communityId, feedElementId, text)`, `getComment`, and
`getCommentsForFeedElement` for these local feed items. The latter accepts
two arguments or an explicit `threadedCommentsCollapsed=false`. These paths use the existing
`FeedComment` records and transaction. `ConnectApi.ConnectApiException` is an
exception type. In an `@IsTest` method without `SeeAllData=true`, a service call
behaves as the org does: it returns a result registered with the matching `setTest`
method, fails the test with the native `System.AssertException` when none is
registered, and otherwise throws the native data-siloed
`System.UnsupportedOperationException` after the captured argument checks.
Project previews can configure [typed Einstein, CMS, and Commerce fixtures](ENTERPRISE_WORKFLOWS.md#connectapi-fixtures-in-local-browser-preview).
Hosted Chatter, Einstein, Data Cloud, credential, and other ConnectApi services remain
outside the local runtime contract.

Salesforce release support is generated from the checked Glade Tools release
contract. Each release snapshot carries a checked source receipt for the exact
Atlas tree (Atlas is the versioned Salesforce developer documentation that the
Glade Tools exporters read), per-family hashes, normalized inventory, and current-only LWC
source/filter decision. A promotion must pass generated-file drift checks, the
full Glade Go suite with the real LWC compiler, exact case or product-test
bindings, all source/endpoint/org windows, complete surface and behavior
denominators, and complete release-note routing. Static documentation or a
classification label does not receive execution credit.

For a new Salesforce release, export the versioned documentation and release
notes with the existing Glade Tools exporters, add and classify the adjacent
delta, route every release-note document, regenerate the compact availability
tables, and extend the declared window only after the exact boundary tests pass.
Keep current-only LWC source provenance distinct from versioned Atlas exports.
The correctness gate also requires both candidate binaries to embed the clean
Git revision named by the gate and records their hashes in its provenance
artifact.

## Upgrade policy

Patch releases should preserve CLI flags, fixture formats, persistent database
schemas, and documented supported behavior.

Minor releases may add capabilities, commands, fixture fields, or server
resources. They may change behavior for `partial`, `stub`, `unsupported`, or
`unknown` features when the new behavior is more Salesforce-compatible or fails
more explicitly.

Major releases may remove deprecated flags or change persistent formats, but
must document the migration path.

## Release notes

Each release note should include:

- Supported-platform artifacts and checksum verification instructions.
- New supported behavior and the tests that cover it.
- Known gaps and unsupported-feature diagnostics that changed.
- Upgrade notes for CLI flags, database schemas, and server API behavior.

Use [`docs/RELEASE_NOTES.md`](RELEASE_NOTES.md) as the ongoing release log.

## Distribution workflow

Use this workflow for an easy, repeatable distribution pass.

1. Prepare release changes.
   - Confirm docs reflect the current command names and setup steps.
   - Add the version's release notes before freezing the release commit and check them with `scripts/release-notes.sh vX.Y.Z`.
   - Commit the changes and run `scripts/release-check.sh` from a clean checkout.
   - Run the first project check from `INSTALL.md` on at least one SFDX project.

2. Merge the release commit to `main` and wait for its main-push `Required CI`
   job to pass. Run the Salesforce correctness workflow in `glade-tools` for
   that exact Glade commit.
   Then cut and push one annotated tag at that commit. The tag message must
   contain exactly one lowercase full-SHA trailer for the tested Tools commit.
   Reuse `bash scripts/release-preflight.sh "$GLADE_SHA" "$TOOLS_SHA"` before
   tagging. Both SHAs must be frozen, full lowercase commit IDs. Do not create a
   trigger commit or move a pushed tag to repair missing authority.

```bash
git tag -a vX.Y.Z "$GLADE_SHA" -m 'Release vX.Y.Z' -m "Glade-Tools-SHA: $TOOLS_SHA"
git push origin refs/tags/vX.Y.Z
```

3. Let the `Release` workflow publish artifacts.
   - The tag gate records the exact successful `Required CI` run and job.
   - The tag gate verifies and records the exact cross-repository Salesforce
     authority before creating the GitHub Release.
   - Artifacts are built to `dist/` with CGO enabled on macOS and Linux runners.
   - `glade doctor --json` must report `"parserOK": true` before an archive is
     written and after extraction; an extracted-binary parse must also pass.
   - Provenance and CycloneDX attestations must verify before platform assets
     are uploaded.
   - `SHA256SUMS.txt`, `index.json`, and `latest/release-manifest.json` are
     published with the release assets.
   - The original Required CI and Salesforce approval JSON records are retained
     with the immutable release and bind the exact product/Tools pair.

4. Follow [Verify Artifacts](DISTRIBUTION_WORKFLOW.md#3-verify-artifacts)
   to check the archive's SHA-256 before extracting it and verify that its
   binary reports the expected version and a working parser.

5. Update distribution channels.
   - After the stable index advances, review the `glade-cli` formula PR and
     its provenance and native install and upgrade checks. Follow the
     [Homebrew tap runbook](DISTRIBUTION_WORKFLOW.md#4-update-homebrew-tap).

6. Announce the release using the published notes.
   - Call out new supported behavior and remaining unsupported boundaries.
   - Announce distribution complete only after the static channel and site point
     to the version and default plus pinned installs report that version and a
     ready doctor result. A green GitHub Release workflow proves GitHub
     publication, not the later static-host or site publication.

`Required CI` and `Salesforce Correctness` are automated exact-SHA release
authorities. The separate `Browser`, `Race` and `Security` workflows and the
local `scripts/release-check.sh` remain required operator or policy checks; the
release tag does not attest that they ran. `Race` for a `main` push starts
after that push's CI workflow completes successfully and runs only the
concurrency selection; the full race matrix runs weekly and on dispatch. A manual Release workflow run on a branch
requires `glade_tools_sha` and verifies the same Salesforce authority, but it
does not publish tag-only assets.

For a release command checklist, use
[`docs/DISTRIBUTION_WORKFLOW.md`](DISTRIBUTION_WORKFLOW.md).
For a real-project smoke pass, use the first project run in
[`docs/INSTALL.md`](INSTALL.md).

## Benchmark checks

Performance-sensitive changes should run the benchmark suite for the touched
areas. A broad one-shot smoke pass is:

```bash
go test -run '^$' -bench . ./internal/apexast ./internal/typesys ./internal/sema ./internal/soql ./internal/dml ./internal/vm ./internal/apextest ./internal/storage ./internal/server ./internal/lsp ./internal/watch
```

Use a fixed `-benchtime` and compare on the same machine when evaluating
regressions.

To measure the complete local gate without changing its cache state, wrap it:

```bash
scripts/perf-release-check.sh \
  --label release-check-warm \
  --cache-mode warm \
  --output /tmp/glade-release-check-warm \
  -- scripts/release-check.sh
```

The wrapper records time, maximum RSS, file I/O, toolchain, commit, command,
and caller-declared cache mode in `release-check.json`. It does not clear,
prime, or replace caches, and it is not a release gate. The wrapped
`scripts/release-check.sh` result remains authoritative. Its validated Go lane
evidence remains under `ci-artifacts/local-release/`, including
`package-summary.json` for each lane.

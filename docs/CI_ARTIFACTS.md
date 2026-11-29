# CI reports and artifacts

This page is the repository companion to [CI reports and artifacts](https://glade.sh/guide/ci-artifacts) on the site.

Glade writes machine-readable check results and saved test reports for CI.

Use the canonical [advisory pilot and enforcing gate](https://glade.sh/guide/ci-artifacts)
for complete workflows. The pinned installer is recommended for CI. You can
also [build from a pinned source checkout](https://glade.sh/guide/build-from-source).
Start advisory: retain failed assessment and test outcomes and artifacts
without making local compatibility an unexpected merge requirement. Install
and doctor failures remain setup failures. Move to an enforcing gate only after
the team validates its chosen scope.

## Which file is which

| File | Written by | Describes |
| --- | --- | --- |
| `reports/glade-check.sarif` | `glade check --format sarif` | Semantic diagnostics for the whole project. |
| `reports/glade-test.json` | `glade test --changed-since origin/main --json` | One run. Only the tests that the git diff against `origin/main` selects. |
| `reports/glade-junit.xml` | the same `glade test` command, with `--junit` | The same run as the JSON file. Same tests, same counts. |

The advisory workflow writes the JSON and JUnit files from one command, so
their counts agree. The enforcing gate writes them from one full-suite command.
The two workflows select different tests; do not compare counts across them.

`glade test changed` is shorthand for `glade test --changed-since`, but it does
not accept `--junit`. Use `--changed-since` when you want JUnit too:

```bash
glade test --project . --changed-since origin/main --json --junit reports/glade-junit.xml --no-progress > reports/glade-test.json
```

## Semantic checks

Use SARIF for code-scanning uploads:

```bash
glade check --project . --format sarif --output glade-check.sarif
```

In GitHub Actions, use `actions/checkout` with `fetch-depth: 0` before
`glade test --changed-since origin/main`. The affected-test selector needs the
git base ref on disk. A shallow clone fails with
`git diff --name-status origin/main: exit status 128` and writes no JUnit file.

Use GitHub annotations for inline workflow logs:

```bash
glade check --project . --format github
```

JSON remains available:

```bash
glade check --project . --format json --output glade-check.json --no-progress
```

`--json` is still accepted as the short form for `--format json`.

## Saved test runs

`glade dev test` writes a saved run directory under `.glade/runs`:

```bash
glade dev test --project . --out .glade/runs
```

Each run contains:

| File | Purpose |
| --- | --- |
| `run.json` | Project, run id, and creation time. |
| `results.json` | Full structured test result. |
| `summary.md` | Console-style human summary. |
| `junit.xml` | JUnit XML for CI test tabs. |
| `events.ndjson` | Watch events when the run came from watch mode. |

Read the latest run as JSON:

```bash
glade report show latest --runs-dir .glade/runs --json
```

Emit GitHub annotations for the latest failing tests:

```bash
glade report github latest --runs-dir .glade/runs
```

Export a browsable HTML artifact:

```bash
glade report export latest --runs-dir .glade/runs --format html --output glade-report.html
```

The default export remains a zip of the saved run directory:

```bash
glade report export latest --runs-dir .glade/runs --output glade-report.zip
```

## Refactor proof reports

Use a proof report when CI needs a branch-change artifact:

```bash
mkdir -p reports
glade report refactor-proof --project . --since origin/main --format html --out reports/glade-refactor-proof.html
glade report refactor-proof --project . --since origin/main --fail-on-api-break --format json
```

The report records the git diff, parse and semantic status, graph impact,
affected-test selection, optional trace summary, and public or global API
warnings. It does not execute the selected tests. Run the relevant tests
separately and inspect their executed counts; a successful report command is
not proof that tests ran.

## Repository release proof

Maintainers run `scripts/release-check.sh` before a tag. Its Go phase validates
the checked package inventory and writes local evidence beneath
`ci-artifacts/local-release/`. Each lane contains:

| File | Purpose |
| --- | --- |
| `events.json` | Raw `go test -json` events for the lane. |
| `package-summary.json` | Validated package ownership and result summary. |

Lanes run one at a time to bound memory; `LOCAL_GO_TEST_JOBS` does not make
them overlap. The site phase runs its proofs exactly once and writes
`site/.vitepress/release-check.json`.

These are local maintainer artifacts, not product command output. Do not commit
them.

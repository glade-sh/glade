---
pageType: reference
canonicalTask: /guide/workflows/ci
---

<script setup>
import releaseManifest from '../../release-manifest.json'

const checkOutcome = '${{ steps.check.outcome }}'
const testsOutcome = '${{ steps.tests.outcome }}'
</script>

# CI reports and artifacts

Glade writes machine-readable check results and saved test reports for CI.
The table below names the command that wrote each report and the tests it
describes. To see the files before wiring CI, run the commands on the
[bundled sample](/guide/quickstart#sample-project).

## Which file is which

| File | Written by | Describes |
| --- | --- | --- |
| `reports/glade-check.sarif` | `glade check --format sarif` | Semantic diagnostics for the whole project. |
| `reports/glade-test-changed.json` | `glade test --changed-since origin/main --json` | One run. Only the tests that the git diff against `origin/main` selects. |
| `reports/glade-test.json` | `glade test --json` | One run. The full suite. |
| `reports/glade-junit.xml` | the same `glade test` command, with `--junit` | The same run as the JSON file written beside it. Same tests, same counts. |

In the advisory workflow the changed-tests JSON and the JUnit file come from one
command, so their counts agree. In the enforcing gate the full-suite JSON and
the JUnit file come from one command. The two workflows select different tests; do not compare counts
across them.

`glade test changed` is shorthand for `glade test --changed-since`, but it
does not accept `--junit`. Use `--changed-since` when you want JUnit too.

## Advisory pilot

Use this workflow while evaluating supported local paths. The pinned installer
is recommended for CI. Use the GitHub CLI (`gh`) and
`GLADE_REQUIRE_PROVENANCE=1` to require the checksum and both attestations
before extraction. You can also [build from a pinned source checkout](/guide/build-from-source).
Review new releases before changing the pin. Add a plugin lock file if the
workflow uses plugins. Commit `glade.yml`; without it `glade doctor` exits 1.
Create it with `glade init --project . --yes`.

```yaml-vue
name: glade-pilot
on: [pull_request]
permissions:
  contents: read
jobs:
  refine:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
        with:
          fetch-depth: 0
      - run: curl -fsSL https://glade.sh/install.sh | env GLADE_VERSION={{ releaseManifest.version }} GLADE_REQUIRE_PROVENANCE=1 sh
      - run: echo "$HOME/.local/bin" >> "$GITHUB_PATH"
      - run: glade version
      - run: glade doctor --project .
      - run: mkdir -p reports
      - name: Assess local source
        id: check
        continue-on-error: true
        run: glade check --project . --format sarif --output reports/glade-check.sarif --no-progress
      - name: Run affected tests
        id: tests
        continue-on-error: true
        run: glade test --project . --changed-since origin/main --json --junit reports/glade-junit.xml --no-progress > reports/glade-test-changed.json
      - name: Record assessment outcomes
        if: always()
        run: |
          echo "check={{ checkOutcome }}" >> "$GITHUB_STEP_SUMMARY"
          echo "tests={{ testsOutcome }}" >> "$GITHUB_STEP_SUMMARY"
      - uses: actions/upload-artifact@v4
        if: always()
        with:
          name: glade-results
          path: reports/
```

Install and doctor failures remain setup failures. Assessment/test failures
are visible in step outcomes and retained artifacts without blocking the pilot
job. Do not mark this job as required until the team chooses the enforcing
contract below.

### What a failure does

Results from running each case on the bundled sample:

| Case | Exit | Files written |
| --- | ---: | --- |
| A selected test fails an assertion | 1 | `glade-test-changed.json` (`status` is `failed`) and `glade-junit.xml` (with a `<failure>` element) |
| `glade check` reports an error | 1 | `glade-check.sarif` with the diagnostic in `results` |
| The diff selects no test | 0 | `glade-test-changed.json` with `status` `empty` and `total` `0` |
| `origin/main` is missing (shallow clone) | 1 | An empty `glade-test-changed.json`. No JUnit file. Glade prints `git diff --name-status origin/main: exit status 128`. |

In the advisory job each of these leaves the step outcome as `failure` and the
job green. The upload step has `if: always()`, so it uploads whatever exists. An
empty JSON file or a missing JUnit file means the test step stopped before it
ran any test. Fix `fetch-depth: 0` first.

A zero-test run exits 0. Read `total` before you treat it as evidence.

## Run the sample in CI {#run-the-sample-in-ci}

This runs the [Quickstart sample](/guide/quickstart#sample-project) test in the
advisory workflow. From `glade-sample/workspaces/default`, commit the project
as its own repository, for example `macrodata-apex`:

```bash
test -f glade.yml || glade init --project . --yes
printf '.glade/\nreports/\n' > .gitignore
git init -b main
git add .
git commit -m "Add Glade sample"
mkdir -p .github/workflows
```

Save the workflow above as `.github/workflows/glade-pilot.yml`. Replace its
`Run affected tests` step with the named test, because a one-commit repository
has no changed tests to select:

```yaml
      - name: Run the named test
        id: tests
        continue-on-error: true
        run: glade test --project . --class RefinementServiceTest --method createsAndLabelsFileRow --json --junit reports/glade-junit.xml --no-progress > reports/glade-test.json
```

Commit the workflow, push the repository to GitHub, and open a pull request.
Expected: the job installs Glade, `glade doctor` ends with `Ready.`, and
`reports/glade-test.json` in the `glade-results` artifact has `total` and
`passed` of `1`. `reports/glade-junit.xml` lists the same one test. Change the
assertion as in the Quickstart to see the `tests` outcome turn to `failure`
while the job stays green. Both files are still uploaded.

## Enforcing gate

After comparing representative results with Salesforce, use this complete
workflow. It has the same pinned setup as the pilot. There is no
`continue-on-error`, so either failure fails the job. The outcome and upload
steps still run after a failure.

```yaml-vue
name: glade-gate
on: [pull_request]
permissions:
  contents: read
jobs:
  refine:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - run: curl -fsSL https://glade.sh/install.sh | env GLADE_VERSION={{ releaseManifest.version }} GLADE_REQUIRE_PROVENANCE=1 sh
      - run: echo "$HOME/.local/bin" >> "$GITHUB_PATH"
      - run: glade version
      - run: glade doctor --project .
      - run: mkdir -p reports
      - name: Check local source
        id: check
        run: glade check --project . --format sarif --output reports/glade-check.sarif --no-progress
      - name: Run local tests
        id: tests
        if: always()
        run: glade test --project . --json --junit reports/glade-junit.xml --no-progress > reports/glade-test.json
      - name: Record outcomes
        if: always()
        run: |
          echo "check={{ checkOutcome }}" >> "$GITHUB_STEP_SUMMARY"
          echo "tests={{ testsOutcome }}" >> "$GITHUB_STEP_SUMMARY"
      - uses: actions/upload-artifact@v4
        if: always()
        with:
          name: glade-results
          path: reports/
```

The test step runs the whole suite, so `glade-test.json` and `glade-junit.xml`
describe the full suite here, not a changed selection.

GitHub skips a step after a failed step unless it has `if: always()`. Without
it, a failed `check` would leave no JSON or JUnit file. With it, both steps run
and the job fails if either one fails. If you prefer to stop at the first
failure, drop `if: always()`; the upload step still runs, with only the
reports produced so far.

Before adopting either variant, intentionally fail a public test and confirm
that the advisory job keeps the reports and the enforcing job fails. On the
sample, change `F-100` to `F-101` in the assertion. Expected: the enforcing job
fails, and `glade-results` holds `glade-test.json` with `status` `failed` and
a JUnit file with one `<failure>`. Choose the test scope your team has
validated; a local gate does not replace the final Salesforce validation.

## Rerun a failure

CI does not keep `.glade/`, so the rerun happens on a machine that has the
branch. Check out the failing commit and run:

```bash
glade test --project . --changed-since origin/main
glade test failed --project .
```

The first command reproduces the CI selection. `glade test failed` (the same as
`glade test --last-failed`) then reruns only the tests that failed in the last
completed run on that machine. It reads `.glade/`, so it has nothing to rerun
on a fresh checkout.

The git examples assume `origin/main` is your intended base ref and is available
locally. Substitute the correct existing ref for your repository before running
changed-test or refactor commands.

## Semantic checks

Use `fetch-depth: 0` when a workflow runs
`glade test changed --project . --since origin/main`. The affected-test selector
needs the git base ref on disk.

Use SARIF for code-scanning uploads:

```bash
mkdir -p reports
glade check --project . --format sarif --output reports/glade-check.sarif
```

Use GitHub annotations for inline workflow logs:

```bash
glade check --project . --format github
```

JSON remains available:

```bash
glade check --project . --format json --output reports/glade-check.json --no-progress
```

`--json` is still accepted as the short form for `--format json`.
JSON output uses the versioned envelope in [Automation and JSON](/guide/automation).

## Saved test runs

`glade dev test` writes a saved run directory under `.glade/runs`:

```bash
glade dev test --project . --out .glade/runs
```

Each run contains `run.json`, `results.json`, `summary.md`, `junit.xml`, and
`events.ndjson`.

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

The default export remains a zip:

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

Upload the files after a gate, even when the test or check step fails:

```yaml
      - uses: actions/upload-artifact@v4
        if: always()
        with:
          name: glade-results
          path: |
            reports/
            .glade/runs
```

`glade check` and `glade test` return non-zero for diagnostics or failed test
outcomes that should block a gate. Use `if: always()` only for upload steps that
must run after a failure. Exit codes are listed in [Exit codes](/guide/exit-codes).

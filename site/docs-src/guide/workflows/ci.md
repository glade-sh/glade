---
description: Add a GitHub Actions workflow that runs your Apex tests without an org or secrets.
pageType: guide
canonicalTask: /guide/workflows/ci
---

<script setup>
import LocalTrace from '../../../.vitepress/theme/LocalTrace.vue'
</script>

# Run tests in CI

Save this as `.github/workflows/apex-tests.yml`. It needs no org and no secrets.

```yaml
name: Apex tests
on: [pull_request]
permissions:
  contents: read
jobs:
  glade:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - run: curl -fsSL https://glade.sh/install.sh | env GLADE_VERSION=%GLADE_VERSION% sh
      - run: echo "$HOME/.local/bin" >> "$GITHUB_PATH"
      - run: mkdir -p reports
      - run: glade test --junit reports/glade.xml
      - uses: actions/upload-artifact@v4
        if: always()
        with:
          name: glade-results
          path: reports/
```

A failing test fails the job. Not ready for that? Add `continue-on-error: true` to the test step. Keep your Salesforce test run before you release.

The workflow pins a release. Review new releases before you change the pin. To require signed release provenance as well as the checksum, add `GLADE_REQUIRE_PROVENANCE=1` beside `GLADE_VERSION`; it uses the GitHub CLI.

## What a failure does {#what-a-failure-does}

| Case | Exit | Files in `reports/` |
| --- | ---: | --- |
| A test fails | 100 | The JUnit file, with a `<failure>` |
| A compile error | 1 | The JUnit file, with the errors |
| The changed-test diff selects nothing | 0 | A report with zero tests |
| `origin/main` is missing (shallow clone) | 1 | No JUnit file; the message ends `exit status 128` |

An exit of `0` with zero tests is not a test run. Read the count. A missing JUnit file means the step stopped before any test ran.

## One failing test, two reports {#case-reports}

The sample's test with `Closed` expected, saved as JUnit and as JSON (`--json`):

<LocalTrace view="ci" />

## Run only changed tests {#changed-tests}

Check out the full history and name the base branch:

```yaml
      - uses: actions/checkout@v4
        with:
          fetch-depth: 0
      # ...
      - run: glade test --changed-since origin/main --junit reports/glade.xml
```

Use `--changed-since` here: `glade test changed` does not accept `--junit`. [How tests are selected](/guide/workflows/apex-tests#changed-tests).

## Advisory trial {#advisory-pilot}

While you compare results with Salesforce, keep the job from blocking merges: add `continue-on-error: true` to the test step and do not make the job required. Install failures still fail the job, and the files still upload. To see the step's outcome in the job summary, give it `id: tests` and add:

```yaml
      - if: always()
        run: echo "tests=${{ steps.tests.outcome }}" >> "$GITHUB_STEP_SUMMARY"
```

## Before you block merges {#enforcing-gate}

Remove `continue-on-error`, then break a test on purpose on a branch and confirm that the job fails and still uploads `glade-results`. Choose the scope (all tests or changed tests) that you have compared with your org.

## Add a source check {#semantic-checks}

`glade check` finds compile problems without running tests. For code scanning, write SARIF; for inline log annotations, use `--format github`, which prints nothing when there is nothing to report.

```yaml
      - id: check
        run: glade check --format sarif --output reports/glade-check.sarif --no-progress
```

Give the test step `if: always()` so it still runs when the check fails. Without it, GitHub skips the steps after a failure.

For JSON instead of text, add `--json --no-progress` to the test step and redirect it to a file in `reports/`; it describes the same run as the JUnit file. See [Output and exit codes](/reference/output). For branch reports and saved runs, see [Project reports](/guide/rich-local-workflows).

## Try the sample in CI {#run-the-sample-in-ci}

Download the [sample](/get-started#no-project-handy), make `case-status` its own repository with the workflow above, push it, and open a pull request. The job passes and `glade-results` holds `glade.xml` with one test. Change `New` to `Closed` on line 7 of `CaseServiceTest.cls`: the job fails and the file lists one failure.

## Rerun a failure on your machine {#rerun}

CI does not keep `.glade/`. Check out the failing commit, then:

```bash
glade test --changed-since origin/main   # or plain glade test
glade test failed
```

## Plugins in CI {#plugin-lock-files}

Only needed if your workflow uses [plugins](/guide/plugins). Lock them, commit `glade.plugins.lock.json`, and restore in CI. Run these from the repository root:

```bash
glade plugins install @glade/performance
glade plugins lock
git add glade.plugins.lock.json
```

```bash
glade plugins restore
glade plugins doctor
```

The lock records name, version, registry, OS, CPU and archive digest, and `restore` never installs a newer version. One entry holds the digest for one platform: **a lock written on a Mac does not restore on a Linux runner** (it fails with `registry asset checksum ... does not match lock`). Write the lock on Linux, in a job or container, and regenerate it there when the version changes. Installing a community or unlisted plugin in CI needs `--yes` or a lock file. Linked local plugins are skipped.

## When a run fails {#diagnose-a-failed-run}

| Symptom | Check |
| --- | --- |
| `glade: command not found` | The install step succeeded, and `$HOME/.local/bin` went into `$GITHUB_PATH` before the Glade steps. |
| `no Salesforce project found` | The job runs where `sfdx-project.json` is. In a monorepo, set `working-directory` or add `--project <path>`. |
| `git diff ... exit status 128` | `fetch-depth: 0`, and the base branch name is right. |
| No tests selected | The diff and base ref. Run the whole suite when in doubt. |
| No reports after a failure | `reports` was created first and the upload step has `if: always()`. |

`glade doctor` checks a project's setup. It exits `1` when there is no `glade.yml`, which `glade test` does not need; `glade init` creates one.

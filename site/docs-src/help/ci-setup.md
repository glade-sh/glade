---
pageType: troubleshooting
canonicalTask: /guide/workflows/ci
---

<script setup>
import releaseManifest from '../../release-manifest.json'
</script>

# CI walkthrough

<div class="docs-intro">
  <p>Find the failed step, check its inputs, and recover the reports you need to diagnose it.</p>
</div>

## Diagnose a failed run

| Symptom | Check next |
| --- | --- |
| `glade: command not found` | Confirm installation succeeded and `$HOME/.local/bin` was added to `$GITHUB_PATH` before the Glade steps. |
| Project discovery fails | Run from the Salesforce DX project root. Use [Quickstart](/guide/quickstart#_3-initialize-local-project-configuration) to create missing configuration safely, then rerun `glade doctor --project .`. |
| Changed-test selection cannot find its base | Confirm `origin/main` exists locally with `git rev-parse --verify origin/main`. Fetch the intended base and enough history; substitute your repository's actual base ref. |
| No tests are selected | Check the changed files and base ref. Follow [changed-test recovery](/help/changed-tests-before-pr); an empty selection does not prove the whole suite passes. |
| Reports are missing after a failed gate | Create `reports` before writing files and upload with `if: always()`. A step that never ran cannot produce its report. |

For a new workflow, start with the [Glade CI quickstart](/guide/workflows/ci).
The illustrated setup below preserves the complete workflow and artifact steps.

The git examples assume `origin/main` is your intended base ref and is available
locally. Substitute the correct existing ref for your repository before running
changed-test or refactor commands.

## Before you start

- The repository uses GitHub Actions.
- Use the [recommended pinned installer or build from a pinned source checkout](/guide/ci-artifacts#advisory-pilot).
- The project can run local checks and tests from a terminal.

## Steps

### 1. Add the workflow

For an evaluation, start with the [advisory pilot](/guide/ci-artifacts#advisory-pilot).
The example below is an enforcing gate: check/test failures fail the job.
Create `.github/workflows/glade.yml`:

```yaml-vue
name: glade
on: [pull_request]

jobs:
  glade:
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
      - run: glade check --project . --format sarif --output reports/glade-check.sarif --no-progress
      - run: glade test changed --project . --since origin/main --json --no-progress > reports/glade-test-changed.json
      - run: glade test --project . --json --junit reports/glade-junit.xml --no-progress > reports/glade-test.json
      - uses: actions/upload-artifact@v4
        if: always()
        with:
          name: glade-results
          path: |
            reports/glade-check.sarif
            reports/glade-test-changed.json
            reports/glade-test.json
            reports/glade-junit.xml
```

Expected: the workflow has `fetch-depth: 0`, creates `reports`, writes SARIF, JSON, and JUnit outputs, and uploads them with `if: always()`.

Each report has its own scope:

| File | Scope |
| --- | --- |
| `reports/glade-check.sarif` | Static check of the whole project: parse and semantic diagnostics |
| `reports/glade-test-changed.json` | Only tests selected from the diff against `origin/main` |
| `reports/glade-test.json` | Every test Glade finds in the project, with no class or method filter |
| `reports/glade-junit.xml` | The same full run, in JUnit format |

A step that fails stops the steps after it, so a failed `check` leaves no test reports. The upload step still runs and attaches what exists.

![Terminal showing a Glade GitHub Actions workflow](/help/screenshots/ci-setup-01-workflow.png)

### 2. Prove the artifact commands locally

Run the same report-producing commands in a terminal:

```bash
mkdir -p reports
glade check --project . --format sarif --output reports/glade-check.sarif --no-progress
glade test changed --project . --since origin/main --json --no-progress > reports/glade-test-changed.json
glade test --project . --json --junit reports/glade-junit.xml --no-progress > reports/glade-test.json
wc -c reports/glade-check.sarif reports/glade-test-changed.json reports/glade-test.json reports/glade-junit.xml
```

Expected: the report files exist and have non-zero size.

![Terminal showing Glade CI artifacts](/help/screenshots/ci-setup-02-artifacts.png)

### 3. Confirm the upload after a failure

The upload step in step 1 has `if: always()`, so it runs after a failed step. Make one test fail on a branch and open the run: the `glade-results` artifact is still attached with the reports that were written.

## Common wrong turn

Changed-test selection needs the base ref on disk. Keep `fetch-depth: 0` when the workflow runs `glade test changed --since origin/main`.

## Next

- [Run changed tests before a PR](/help/changed-tests-before-pr)
- [CI reports and artifacts](/guide/ci-artifacts)

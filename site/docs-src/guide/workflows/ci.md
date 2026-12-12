---
pageType: guide
canonicalTask: /guide/workflows/ci
---

<script setup>
import LocalTrace from '../../../.vitepress/theme/LocalTrace.vue'
</script>

# Glade CI quickstart

Use Glade in CI when pull requests need local checks, affected tests, saved
reports, and stable process exits.

The git examples assume `origin/main` is your intended base ref and is available
locally. Substitute the correct existing ref for your repository before running
changed-test or refactor commands.

Start from a complete workflow file, then use this page for the individual
commands:

- [Advisory pilot](/guide/ci-artifacts#advisory-pilot): changed tests and SARIF; failures do not block the job.
- [Run the sample in CI](/guide/ci-artifacts#run-the-sample-in-ci): the same workflow with the sample test, in a one-commit repository.
- [Enforcing gate](/guide/ci-artifacts#enforcing-gate): full suite and JUnit; failures block the job.

## Before you start

Use the [recommended pinned installer or a pinned source build](/guide/ci-artifacts#advisory-pilot).
Choose the [advisory pilot](/guide/ci-artifacts#advisory-pilot) while
evaluating Glade. Use the [enforcing gate](/guide/ci-artifacts#enforcing-gate)
only for paths your team has validated. Neither replaces Salesforce validation.

Fetch enough git history for `origin/main`. Create `reports` before writing
artifacts. Use JSON, SARIF, and JUnit for machines; keep human output for local
runs.

## Steps

The three reports cover different scopes:

| Report | Command | Scope |
| --- | --- | --- |
| SARIF | `glade check --format sarif` | All project source |
| JSON | `glade test changed --json` | Only tests affected since the base ref. It can select zero tests. |
| JUnit | `glade test --junit` | The full suite |

Write SARIF for code scanning:

```bash
mkdir -p reports
glade check --project . --format sarif --output reports/glade-check.sarif
```

Run changed tests as JSON:

```bash
glade test changed --project . --since origin/main --json --no-progress > reports/glade-test-changed.json
```

Write JUnit:

```bash
glade test --project . --junit reports/glade-junit.xml --no-progress
```

## Expected output

`glade check` writes SARIF to the report path. Changed tests write JSON to
`reports/glade-test-changed.json`. JUnit output lands in `reports/glade-junit.xml`. Non-zero exit codes
mark failed gates.

The [Quickstart edit](/guide/quickstart#edit) produces these three results
from one local run of the API 65.0 sample.

<LocalTrace view="ci" />

::: details Reproduce these reports
With `Closed` on line 7 of `CaseServiceTest.cls`, run this in `case-status`.

```bash
mkdir -p reports
glade test --project . --class CaseServiceTest --method savesCaseStatus --json --junit reports/glade-junit.xml --no-progress > reports/glade-test.json
```

The command exits `100`. Both files remain in `reports/`.
:::

## Common wrong turn

Do not hide failed checks with broad `|| true` shell glue. Let Glade fail the
gate, then upload artifacts with the CI system's always-run upload step.

## Deeper reference

- [CI reports and artifacts](/guide/ci-artifacts)
- [Automation and JSON](/guide/automation)
- [Exit codes](/guide/exit-codes)
- [CI walkthrough](/help/ci-setup)

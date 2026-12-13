---
pageType: guide
canonicalTask: /guide/workflows/ci
---

<script setup>
import LocalTrace from '../../../.vitepress/theme/LocalTrace.vue'
</script>

# Glade CI quickstart

Run Glade on pull requests without org credentials. Keep Salesforce
validation as a separate gate.

- [Try the Case sample](/guide/ci-artifacts#run-the-sample-in-ci) in a new repository.
- [Start an advisory pilot](/guide/ci-artifacts#advisory-pilot) to report changes without blocking a merge.
- [Enforce the full suite](/guide/ci-artifacts#enforcing-gate) once you’ve validated the paths your team uses.

## Before you start

Use the [recommended pinned installer or a pinned source build](/guide/ci-artifacts#advisory-pilot).
Fetch enough history to compare against `origin/main`. Substitute your base
ref if it differs. Create `reports` before writing artifacts.

## Steps

These commands run separately. The command determines which tests a report covers.

<div class="glade-step-table">

| Report | Command | Scope |
| --- | --- | --- |
| SARIF | `glade check --format sarif` | All project source |
| JSON | `glade test changed --json` | Only tests affected since the base ref. It can select zero tests. |
| JUnit | `glade test --junit` | The full suite |

</div>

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

## One test, two reports {#case-reports}

Run the [edited Case test](/guide/quickstart#edit) once with both `--json`
and `--junit`. Both files describe the same failure in the API 65.0 sample.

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

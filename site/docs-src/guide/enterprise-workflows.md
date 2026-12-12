---
pageType: guide
canonicalTask: /guide/enterprise-workflows
---

# Enterprise workflows

Use these commands when a large Apex project needs a map before it needs edits.
The reports use local evidence. They do not claim exact Salesforce behavior.
None of them runs your tests. A report that passes is not a test result; use
`glade test` for that.

The git examples assume `origin/main` is your intended base ref and is available
locally. Substitute the correct existing ref for your repository before running
changed-test or refactor commands.

## Before you start

Run from the Salesforce DX project you want to assess. Confirm project
discovery with `glade doctor --project .`, and create the report directory
shown by each command before writing its artifact.

## Assessment

Generate a codebase assessment:

```bash
mkdir -p reports
glade report assess --project . --format html --out reports/glade-assessment.html --include-metadata --include-tests
```

The report includes inventory, top risk signals, trigger map, SOQL and DML
counts, async and callout indicators, fflib-style inventory, test health,
findings, and known limitations.

## Cruft and dead code

Scan for conservative delete, deprecate, review, and do-not-delete candidates:

```bash
mkdir -p reports
glade report cruft --project . --format html --out reports/glade-cruft.html
```

Global and public symbols are protected by default. A global package API is
not a safe-delete candidate. Dynamic Apex, string dispatch, custom metadata
routing, Aura, LWC, and invocable exposure lower confidence.

## Refactor proof

Collect proof for a branch change:

```bash
mkdir -p reports
glade report refactor-proof --project . --since origin/main --format html --out reports/glade-refactor-proof.html
```

The proof report records git diff, parse and semantic status, graph impact,
affected-test selection, optional trace summary, and public or global API
warnings.

Use `--fail-on-api-break` when CI should fail on public or global API
changes:

```bash
glade report refactor-proof --project . --since origin/main --fail-on-api-break --format json
```

## Read a sample report

On the three-class sample from the [Examples guide](/guide/examples#refinement-service),
`glade report assess --format json` gives `status` `pass` and these values:

| Section | Value | What it tells you |
| --- | --- | --- |
| Inventory | 3 Apex classes, 0 triggers, 1 test | The size of the map. |
| Top risks | `RefinementService` low, score 25; `FileRow` low, score 20 | A static ranking from the graph and source indicators. It is not a measured cost. |
| SOQL and DML | 1 query, 1 DML operation | Counts from source text. |
| Async and callouts | 0 and 0 | Source text scan. Dynamic dispatch is not seen. |
| Test health | 1 test class; "Tests per class" reads 0.33, which is 1 test class over 3 classes | A count, not coverage. |

Every report ends with limitations such as "static graph references are
conservative". Read them before you act on a score.

`glade report cruft` on the same sample returns one low-severity finding,
`test_only_cleanup`, for `RefinementServiceTest`: "unreferenced test-only
symbol", confidence `medium`. Nothing calls a test class, so it looks
unreferenced. The recommendation is to confirm no test data contract depends on
it. That is a prompt to look, not a delete list.

`glade report refactor-proof --since origin/main` on a branch that edits
`FileRow.cls` returns `status` `warn`. The stages `parse_check`,
`semantic_check`, `git_diff`, `graph_impact` and `api_surface_delta` are `pass`.
`affected_tests` is `not_run`, with the finding "affected test execution is not
wired for refactor proof yet", and `runtime_trace` is `not_run` until you pass
`--trace`. The `warn` is the report saying that no test ran. Run the tests, then
pass the trace.

## Graph, references, and traces

Build the project graph directly:

```bash
glade inspect graph --project . --json
glade inspect definition --project . --symbol FileRow.label
glade inspect references --project . --symbol FileRow.label --json
glade refactor rename --project . --symbol RefinementService --to FileRefinementService --dry-run --json
```

Definition, reference, and rename commands use the same code-intelligence graph
as LSP definition, references, rename, hover, and completion. On the sample,
the rename dry run reports two edits: the class declaration and the call in
`RefinementServiceTest`. `--dry-run` writes nothing.

Write a local test trace, then summarize it in a proof report. With the trace,
`runtime_trace` becomes `pass` and the `runtime_trace` finding goes away.
`affected_tests` stays `not_run`, so `status` stays `warn`:

```bash
mkdir -p reports
glade test --project . --class RefinementServiceTest --trace reports/glade-trace.json --json
glade report refactor-proof --project . --since origin/main --trace reports/glade-trace.json --format html --out reports/glade-refactor-proof.html
```

## Known limits

- Static graph references are conservative and may over-select.
- Dynamic Apex and metadata-driven dispatch reduce confidence.
- Global and public managed-package APIs are never safe-delete candidates.
- Service config validation exists before full runtime fixture injection.
- Compatibility and support-map generation remain plugin-owned.

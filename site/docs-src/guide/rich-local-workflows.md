---
description: Build change, dependency and cleanup reports from your project, and package them for review.
pageType: reference
canonicalTask: /guide/rich-local-workflows
---

# Project reports

Map a large project before you change it, and keep evidence of a change. The reports use local information, do not claim Salesforce behavior, and **none of them runs your tests**. Run `glade test` for that. Run these from your project; create `reports/` first, and replace `origin/main` with your base ref, which must exist locally.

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

## What the sample shows {#sample}

On the three classes of the [sample](/get-started#no-project-handy), `glade report assess --format json` has `status` `pass`, 3 Apex classes, 0 triggers and 1 test, and ranks `CaseService` low risk (score 25) and `CaseStatusController` low (score 20). The ranking comes from the call graph and the source text; it is not a measured cost, and its SOQL, DML, async and callout counts are source scans that miss dynamic dispatch. "Tests per class" is a count, not coverage. Read each report's limitations before you act on a score.

`glade report cruft` reports `warn`: the test class is an unreferenced test-only symbol (nothing calls a test class, so this is a prompt to look, not a delete list) and `CaseStatusController` needs review because metadata refers to it. After an edit to `CaseService.cls`, `glade report refactor-proof --since HEAD` also reports `warn`: parse, semantic, diff, graph and API checks pass, but `affected_tests` is `not_run`, and `runtime_trace` is `not_run` until you pass `--trace`. The `warn` means no test ran.

## Graph, references, and traces

Build the project graph directly:

```bash
glade inspect graph --project . --json
glade inspect definition --project . --symbol CaseService.createCase
glade inspect references --project . --symbol CaseService.createCase --json
glade refactor rename --project . --symbol CaseService --to TicketService --dry-run --json
```

Definition, reference, and rename commands use the same code-intelligence graph
as the language server. On the sample, the rename dry run reports three edits
(the class, the test and the controller) and writes nothing.

Write a local test trace, then summarize it in a proof report. With the trace,
`runtime_trace` becomes `pass` and the `runtime_trace` finding goes away.
`affected_tests` stays `not_run`, so `status` stays `warn`:

```bash
mkdir -p reports
glade test --project . --class CaseServiceTest --trace reports/glade-trace.json --json
glade report refactor-proof --project . --since origin/main --trace reports/glade-trace.json --format html --out reports/glade-refactor-proof.html
```

## Known limits {#enterprise-workflows}

- Static graph references are conservative and may over-select.
- Dynamic Apex and metadata-driven dispatch reduce confidence.
- Global and public managed-package APIs are never safe-delete candidates.
- Service config validation exists before full runtime fixture injection.
- Compatibility and support-map generation remain plugin-owned.

## Saved test runs {#saved-runs}

`glade dev test` saves a run under `.glade/runs`, with `run.json`, `results.json`, `summary.md`, `junit.xml` and `events.ndjson`. `glade dev watch` saves there too, when you stop it.

```bash
glade dev test
glade report show latest --json
glade report github latest
glade report export latest --format html --output glade-report.html
glade report export latest --output glade-report.zip
```

`github` prints annotations for the latest failing tests. A default export is a zip. In CI, upload `.glade/runs` with `reports/` using `if: always()`.

## Package artifacts {#package-artifacts}

```bash
glade package build --project . --namespace pkg --version 1.2.3 --output .glade/pkg-1.2.3.json --progress
glade package info .glade/pkg-1.2.3.json --json
glade package validate .glade/pkg-1.2.3.json
glade package diff .glade/pkg-1.2.2.json .glade/pkg-1.2.3.json --json
glade plugins install @glade/orgpackage
glade package capture --target-org packaging --namespace pkg --output .glade/packages/pkg.glade-package.json --config-snippet
```

The diff reports added, removed, and changed global Apex types, custom objects,
and source hash changes.

Use `glade package build` when the package source is on disk. Use
`glade package capture` when a local project depends on an installed package
but should not carry the package source. It dispatches to
`glade orgpackage capture` when `@glade/orgpackage` is installed or linked.
The captured artifact supplies global Apex signatures, schema, labels, static
resources, and code-intelligence symbols.

Consume a captured artifact from `glade.yml`:

```yaml
project:
  managedPackageDependencies: ["pkg:artifact:.glade/packages/pkg.glade-package.json:1.2.3.4"]
```

Captured package methods compile from signatures. They do not run local behavior
unless a shim root supplies source:

```yaml
project:
  packageShims: ["pkg:test-support/package-shims/pkg"]
```

The artifact remains the contract. `packageShims` supplies local source bodies
under the package namespace.

## Progress

Longer local commands write progress to stderr. Machine-readable command output
stays on stdout.

```bash
glade parse force-app --progress
glade package build --project . --namespace pkg --output .glade/pkg.json --progress
glade db seed --db .glade/refinement-local.sqlite --project . --progress data/file-rows.json
```

Use `--progress-json` when an editor or wrapper wants NDJSON progress events.
Use `--no-progress` for silent scripts. Commands that already had `--quiet`
keep it as an alias.

## Terminal UI

Use `glade tui` when you want one terminal surface for common local work. It
opens boards for project checks, local tests, persistent data, and plugins.

```bash
glade tui --project .
glade tui --project . --view tests
glade tui --project . --db .glade/refinement-local.sqlite --view data
glade tui --project . --db .glade/refinement-local.sqlite --view data --target-org devhub --object Account
```

The test and data commands can open the same boards:

```bash
glade test --ui --project .
glade db --ui --db .glade/refinement-local.sqlite --project .
```

## Data tools {#data}

Seeding, the seed wizard and Salesforce imports are in [Work with local data](/guide/workflows/local-data). For the Playground wizard see [the Playground](/guide/playground#playground).

---
pageType: guide
canonicalTask: /guide/examples
---

# Built-in examples

Use `glade examples` to find local playground examples without opening the website.

```bash
glade examples
glade examples --tag limits
glade examples show refinement-service
glade examples run refinement-service
```

The [Quickstart](/guide/quickstart#sample-project) uses `refinement-service`
for its first journey. `--once` writes it to disk without starting a server:

```bash
glade playground --example refinement-service --once --data-root glade-sample
cd glade-sample/workspaces/default
test -f glade.yml || glade init --project . --yes
glade test --project . --class RefinementServiceTest --method createsAndLabelsFileRow --no-progress
```

## Open it in the browser workbench

After the first test passes, open the same example in the browser:

```bash
GLADE_EXAMPLE_DIR="$(mktemp -d)"
glade playground --data-root "$GLADE_EXAMPLE_DIR/playground" --db "$GLADE_EXAMPLE_DIR/org.sqlite" --example refinement-service --open
```

Select **Continue** on the **Open local preview** confirmation. For HTTP clients
without browser origin metadata, send `X-Glade-Client: 1`. Stop the workbench
with Ctrl-C after its files load. The managed workspace is
`$GLADE_EXAMPLE_DIR/playground/workspaces/default`; the commands above work
there too.

## Names the guides share

Tutorials across this site use these names. Change them here first.

| Name | Value |
| --- | --- |
| Example id | `refinement-service` |
| Classes | `RefinementService`, `FileRow` |
| Test class and method | `RefinementServiceTest.createsAndLabelsFileRow` |
| Data root for the first run | `glade-sample` |
| Project directory | `glade-sample/workspaces/default` |
| Breakpoint line | `RefinementService.cls` line 4, `insert account;` |
| Local org | `refinement-local` |
| Seed record | `Refine 01` with account number `F-100` |
| Repository for CI | `macrodata-apex` |

## Other examples

`glade examples` lists every built-in id. Use `--tag <tag>` to filter.

| ID | Tags |
| --- | --- |
| `refinement-service` | DML, SOQL, classes |
| `contact-relationship-drill` | relationships, contacts, SOQL |
| `trigger-contact-task` | triggers, DML, SOQL |
| `bulk-trigger-rollup` | bulk, triggers, limits |
| `collection-selector` | collections, SOQL, reports |
| `deal-desk-discount-guard` | DML, SOQL, triggers, limits |
| `limit-counter-drill` | limits, DML, SOQL |
| `governor-limits-strict` | limits, strict, SOQL |
| `map-selector-drill` | maps, SOQL, collections |
| `org-diff-review-loop` | DML, SOQL, updates, org diff |
| `org-diff-dml` | org diff, DML, updates |
| `persist-mode-ledger` | persist, org diff, SOQL |
| `renewal-health-scorecard` | DML, SOQL, contacts, limits |

`glade examples run <id>` prints the browser command. It does not modify your
Salesforce DX project. The browser command writes the example to its managed
scratch workspace and may create the configured SQLite org database beside it.
`--reset-on-start` clears both managed workspace and org state. Use the
[Quickstart](/guide/quickstart#sample-project) for the terminal-only
first run. The workbench command above uses a fresh data root to keep the
example separate from existing managed workspaces. A non-empty workspace
requires `--reset-on-start` before Glade will replace it.

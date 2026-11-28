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

## Other examples

Useful first examples:

| ID | Use it for |
| --- | --- |
| `refinement-service` | Classes, SOQL, DML, and one named test |
| `deal-desk-discount-guard` | Trigger and limit behavior |
| `limit-counter-drill` | Governor limit counters |
| `org-diff-review-loop` | Local state diffs after DML |

`glade examples run <id>` prints the browser command. It does not modify your
Salesforce DX project. The browser command writes the example to its managed
scratch workspace and may create the configured SQLite org database beside it.
`--reset-on-start` clears both managed workspace and org state. Use the
[Quickstart](/guide/quickstart#sample-project) for the terminal-only
first run. The workbench command above uses a fresh data root to keep the
example separate from existing managed workspaces. A non-empty workspace
requires `--reset-on-start` before Glade will replace it.

---
description: Run a snippet of anonymous Apex with glade exec, or try it in the browser with glade playground.
pageType: guide
canonicalTask: /guide/playground
---

# Try anonymous Apex

Run a snippet from your project folder:

```bash
glade exec "System.debug('Hi');"
```

```text
Glade exec

✓ Anonymous Apex executed

Debug:
  USER_DEBUG Hi

Limits:
  SOQL queries    0 / 100
  DML statements  0 / 150
  CPU time        1ms / 10000ms

Log:
  .glade/logs/exec-20261222T032149Z.apexlog
```

It can use your own classes, SOQL and DML. It uses local data, not your org's.

- **Run a file:** `glade exec "$(cat scratch.apex)"`
- **Keep the records:** nothing is saved unless you name a database, for example `glade exec --project . --db .glade/envs/dev.sqlite "insert new Account(Name='Local');"`. Add `--dry-run` to run against that database and discard the changes.
- **See the debug log:** add `--debug-log -` for a Salesforce-style log.
- **Use in a script:** add `--json`.

Prefer a browser? Run `glade playground`.

## In VS Code {#in-vs-code}

With the [extension](/guide/editor#install) installed, run `Glade: Open Anonymous Apex Scratch` from the Command Palette, paste a snippet, and press `Cmd+Enter` (`Ctrl+Enter` on Linux).

![VS Code showing an anonymous Apex scratch buffer](/help/screenshots/anonymous-apex-scratch-01-buffer.png)

`Glade: Execute Local Anonymous Apex` also works on a saved `.apex` file, where the shortcut does not. Select part of the buffer to run only that. `Glade: Debug Local Anonymous Apex` steps through it. Runs in the editor write to the active [data environment](/guide/workflows/local-data).

![VS Code showing an anonymous Apex debug log](/help/screenshots/anonymous-apex-scratch-02-run.png)

## In a browser {#playground}

```bash
glade playground --open
```

The Playground runs on your computer; this website does not execute Apex. It edits and runs snippets and SOQL and shows the logs, variables, limits, data changes and problems of each run. It prints a **Sign-in link** that opens it already signed in; `--open` uses it for you. Browsers send a sign-in cookie to every port on 127.0.0.1, so while the Playground runs, do not open a local server that you do not trust in the same browser.

![Glade Playground showing built-in examples, Apex source, the Run action, and a passing local result](/playground-overview.png)

- `glade playground --project .` works on your own project.
- Records are kept in `.glade/playground/org.sqlite` in the current folder, or the file you give `--db`. `--no-db` keeps them in memory. That does not stop Glade writing files: without `--project` it keeps a scratch workspace and a result cache under `.glade/playground` (change with `--data-root`). Delete that folder to remove them.
- `--reset-on-start` clears the scratch workspace and records. It refuses `--project`, so it cannot delete your source.
- `glade playground --wizard --project .` prints a serve command without starting it.

In-memory records are not a security sandbox: files in the workspace and integrations you choose have their own limits.

## Built-in examples {#examples}

```bash
glade playground --example refinement-service --open
glade playground --list-examples
```

<span id="refinement-service"></span>

| Example id | Shows |
| --- | --- |
| `contact-relationship-drill` | Relationships and SOQL |
| `refinement-service` | DML, SOQL and classes |
| `trigger-contact-task` | A before-insert trigger |
| `bulk-trigger-rollup` | Bulk trigger rollup and limits |
| `collection-selector` | Collections and reports |
| `deal-desk-discount-guard` | DML, triggers and limits |
| `limit-counter-drill` | Governor counters |
| `governor-limits-strict` | Strict limits |
| `map-selector-drill` | Maps and SOQL |
| `org-diff-review-loop` | Updates and data changes |
| `org-diff-dml` | Data changes after DML |
| `persist-mode-ledger` | Saved records |
| `renewal-health-scorecard` | DML, SOQL and limits |

`glade examples` lists them with tags (`--tag limits` filters), `glade examples show <id>` describes one and `glade examples run <id>` prints the command to open it. An example opens in the scratch workspace, never in your project, so `--example` cannot be combined with `--project` or `--project-ref`. If the workspace is not empty, add `--reset-on-start`.

To have an example as files, for instance `refinement-service`:

```bash
glade playground --example refinement-service --once --data-root glade-sample
cd glade-sample/workspaces/default
glade test
```

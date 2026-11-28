---
pageType: guide
canonicalTask: /guide/playground
---

# Use the local Playground

<div class="docs-intro">
  <p class="docs-intro-eyebrow">Playground</p>
  <p>Use built-in examples when you want a safe scratch workspace. Use <code>--project</code> when you want to run against a local Salesforce DX project.</p>
  <ul>
    <li>Start examples without touching project source.</li>
    <li>Persist or reset local org state.</li>
    <li>Inspect snippets, SOQL, DML, limits, traces, and diffs.</li>
  </ul>
</div>

`glade playground` starts a local browser workbench for Apex snippets, SOQL, DML, logs, limits, traces, and local org diffs. It runs from your machine and can use built-in examples, a scratch workspace, or a Salesforce DX project.

This is the actual locally hosted runtime. The website's
[capability explorer and replay](/guide/workbench) do not execute visitor Apex.
Memory-only org state does not mean a process sandbox: local workspace files
and explicitly chosen workflow integrations have their own boundaries.

## Before you start

Confirm `glade version` works. Built-in examples create a managed scratch
workspace; no existing Salesforce DX project is needed. Choose `--project`
only when you intend to use a project already on disk.

## Read the surface

![Glade Playground showing built-in examples, Apex source, the Run action, and a passing local result](/playground-overview.png)

1. **Examples or project tree** selects the source workspace.
2. **Apex Source** shows the current class.
3. **Execute Anonymous** holds the runnable scenario.
4. **Run** executes the supported path against the selected local state.
5. **Output** shows status, time, DML, rows, logs, variables, limits, org diff, and problems.
6. The database control and reset action show whether state is memory-only or persisted.

## Two-minute first scenario

Start the built-in examples with memory-only state:

```bash
glade playground --examples --no-db --addr 127.0.0.1:1789 --open
```

On the first direct browser open, select **Continue** on the **Open local
preview** confirmation. Then choose **Account + Contact Query** to load and run it in one click. Then inspect
the Apex class, anonymous script, and result; press **Run** again after an edit.

For command-line requests to the local listener, send the client header:

```bash
curl -H 'X-Glade-Client: 1' http://127.0.0.1:1789/healthz
```

Expected: Status shows `pass`, DML shows `2`, Rows shows `4`, and Logs contains
`contacts: 3`. Close the server with `Ctrl-C`; memory-only state is discarded.

Start directly on another built-in example when the basic loop is familiar:

```bash
glade playground --example deal-desk-discount-guard --addr 127.0.0.1:1789 --open
```

`--example` uses the managed scratch workspace. It cannot be combined with `--project` or `--project-ref`.

## Start from a Salesforce DX project

```bash
glade playground --project . --db .glade/playground/org.sqlite --open
```

Print a ready command without starting the server:

```bash
glade playground --wizard --project . --examples
```

## Persist or reset local state

Persist playground org state to SQLite:

```bash
glade playground --db .glade/playground/org.sqlite --addr 127.0.0.1:1789 --open
```

Clear the scratch workspace and local org state before startup:

```bash
glade playground --examples --reset-on-start --addr 127.0.0.1:1789 --open
```

`--reset-on-start` refuses `--project` so it does not delete project source.

## Use memory-only state

Use memory-only org state:

```bash
glade playground --no-db --addr 127.0.0.1:1789 --open
```

Without `--no-db`, org state persists to `.glade/playground/org.sqlite` in the
current directory.

## List examples

Print local examples without starting a server:

```bash
glade playground --list-examples
```

## Built-in examples

| Group | Example | Command |
| --- | --- | --- |
| Data and SOQL | Account + Contact Query | `glade playground --example contact-relationship-drill` |
| Data and SOQL | Refinement Service | `glade playground --example refinement-service` |
| Triggers and DML | Before Insert Trigger | `glade playground --example trigger-contact-task` |
| Triggers and DML | Bulk Trigger Rollup | `glade playground --example bulk-trigger-rollup` |
| Data and SOQL | Collection Selector | `glade playground --example collection-selector` |
| Business workflow | Deal Desk Discount Guard | `glade playground --example deal-desk-discount-guard` |
| Limits | Governor Counter Drill | `glade playground --example limit-counter-drill` |
| Limits | Governor Limits (strict) | `glade playground --example governor-limits-strict` |
| Data and SOQL | Map Selector Drill | `glade playground --example map-selector-drill` |
| Org diff and persistence | Org Diff Review Loop | `glade playground --example org-diff-review-loop` |
| Org diff and persistence | Org Diff after DML | `glade playground --example org-diff-dml` |
| Org diff and persistence | Persist Mode Ledger | `glade playground --example persist-mode-ledger` |
| Business workflow | Renewal Health Scorecard | `glade playground --example renewal-health-scorecard` |

## What the playground shows

- Load built-in examples and inspect every source file.
- Try a small Apex behavior before adding it to a project.
- Inspect SOQL, DML, limits, traces, and org state in one place.
- Reproduce a compatibility gap before writing a fixture.

## Troubleshooting

Use `--reset-on-start` with built-in examples when the scratch workspace or
local org state gets stale. Use `--no-db` to keep org state in memory instead
of writing `org.sqlite`. It does not stop Glade from writing files.

Without `--project`, Glade writes under the data root: the managed workspace in
`workspaces/default` and a result cache. The data root is `.glade/playground` in
the current directory unless you pass `--data-root`. To remove what the
Playground wrote, stop the server and delete that directory.

::: tip Try it
Start the local playground with built-in examples:

```bash
glade playground --examples --addr 127.0.0.1:1789 --open
```
:::

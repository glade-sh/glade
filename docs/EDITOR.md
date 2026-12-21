# Editor integration

This page is the repository companion to [Use Glade in VS Code](https://glade.sh/guide/editor) on the site.

`glade` exposes editor-facing entry points through normal CLI commands. DAP has
live VM pause/step primitives, LSP uses full-project indexing at startup with
open-buffer overlays, and watch mode uses native file watching with polling
fallback.

## VS Code extension

Glade ships a VS Code extension in release archives. Install Glade first, then
install the bundled VSIX:

```bash
glade editor doctor vscode
glade editor install vscode --force
code --list-extensions --show-versions
glade editor doctor vscode --editor cursor
glade editor install vscode --editor windsurf --force
```

Omit `--editor` for VS Code. Cursor and Windsurf use the same bundled VSIX
through their own install targets.

`editor doctor` checks editor and bundled VSIX availability; it does not prove
the extension is installed or activated. Confirm `glade.vscode-glade` in the
extension list, then open an Apex file in your project. No particular theme
or clean profile is required. Marketplace publication is not part of this
bundled-install path.

From a source checkout, build the local VSIX once and run the same install
command from anywhere inside the checkout:

```bash
npm --prefix contrib/vscode-glade install
npm --prefix contrib/vscode-glade run package
glade editor install vscode --force
```

Glade uses the same parser, semantic checks, VM, storage, test runner, LSP, and
DAP as the CLI. Glade actions stay local; Salesforce actions stay org-backed.

The git examples assume `origin/main` is your intended base ref and is available
locally. Substitute the correct existing ref for your repository before running
changed-test or refactor commands.

The extension adds a `Glade` Activity Bar and a `Glade: Open Home` command for
the local Apex loop. It does not replace org-backed commands, CodeLens,
language features, or scratch org test runs. Glade surfaces use `Glade: ...`
command titles, `glade.*` command ids, a separate `Glade Apex` Test Explorer
controller, and CodeLens labels that include `Local`.

The Command Palette also exposes `Glade: Open TUI`, `Glade: Open Tests TUI`,
`Glade: Open Data TUI`, and `Glade: Open Plugins TUI`. These commands open a
terminal and run `glade tui` against the current project. The data TUI uses the
active local data environment. When `Glade: Check Salesforce Org` has found a
ready target, the data TUI passes that target to the import-from-org action.

The sidebar shows:

- Start Here: SFDX root, active local data environment, local DB state, watch
  state, last run state, plugin action count, the **Run changed tests** row, and
  a shortcut into Glade Home.
- Tests: changed tests, failed tests, and warm watch controls.
- Data Environments: named SQLite-backed local org states.
- Data Browser: inspect the active local data environment. Seed, reset, export,
  and environment actions remain available from Glade Home.
- Apex & SOQL: anonymous Apex and SOQL scratch buffers, saved entries, and last
  results.
- Debug and Plugins: optional views for breakpoints, local debug actions,
  installed plugins, plugin actions, and plugin artifacts.

## Daily local Apex loop

Open the Glade Activity Bar and start in **Start Here**.
Use **Glade: Open Home** when you want the task-first hub. Its first tab keeps
run, data, debug, Salesforce, and ship actions together. Its state tab shows
project root, active Glade org, active data environment, Salesforce target,
tests, watch state, and plugin reports.

1. Confirm the SFDX root and active local data environment.
2. Click **Run changed tests** (the command `Glade: Run Changed Local Tests`)
   before pushing work to a scratch org.
3. Create or start the Glade org when you need the local Salesforce-shaped
   API. It is separate from the active SQLite data environment.
4. Use Glade Home to clone, seed, reset, inspect, and export local state.
5. Use org-backed tools for deploy, retrieve, org tests, SOQL Builder, and Code Analyzer.

Glade actions are local. Salesforce actions stay org-backed.

## Native VS Code surfaces

Glade uses one Activity Bar item and one Status Bar item. The sidebar shows
Start Here, Tests, Data Environments, Data Browser, Apex & SOQL, and optional
Debug and Plugins views.

Local Apex tests appear in the native VS Code Testing view under `Glade Apex`.
Glade does not add a second Apex Tests sidebar tree. Breakpoints stay in the
normal editor gutter and debug state stays in VS Code Run and Debug.

The Status Bar shows short local state, such as `Glade: dev`,
`Glade: dev 18ms`, `Glade: dev no DB`, or `Glade: plugin 2 reports`.
Details stay in the tooltip: project root, active DB, plugin report counts,
and last command. Click it to switch data, inspect local data, run changed tests,
manage plugins, or open output.

The default local data environment is `dev` at `.glade/envs/dev.sqlite`.
`Glade: Execute Local Anonymous Apex`, CodeLens debug, and Test Explorer debug
all pass the active DB to Glade. Run the equivalent commands for the default
environment from the project root:

```bash
project_root=.
active_db=.glade/envs/dev.sqlite
mkdir -p reports
glade exec --project "$project_root" --db "$active_db" --log-out reports/exec.log "insert new Account(Name='local');"
glade dap --project "$project_root" --db "$active_db"
```

Configure more environments in workspace settings:

```json
{
  "glade.environments": [
    { "name": "dev", "dbPath": ".glade/envs/dev.sqlite" },
    { "name": "feature", "dbPath": ".glade/envs/feature.sqlite" }
  ],
  "glade.activeEnvironment": "dev"
}
```

## LWC and Visualforce preview

LWC and Visualforce preview are CLI preview features. They remain available
through `glade dev`, but the VS Code extension does not start, stop, list, or
monitor those servers until the preview workflow is steadier.

Verify the bundled toolchain:

```bash
glade toolchain status
```

Start the preview servers from a terminal:

```bash
glade dev lwc --project . --open
glade dev lwc --project . --context accountRecord --open
glade dev vf --project . --port 8080 --open
```

LWC opens the Workbench Console, also available at `/lwc`. Component Lab
filters exposed LWCs, reads target metadata and `@api` properties, edits preview
properties and page context, and switches desktop, tablet, and phone form
factors. Page Workbench groups discovered tab, app, home, record, Flow, action,
utility, and community routes. The debug dock records Console, Apex, LDS Cache,
Network, Events, and Issues, including recent save and rebuild runs. Raw
preview routes use `/lwc/preview/...`. Builder mode is `/lwc/builder`.
Visualforce routes use `/apex/<Page>` and render as the seeded local user. Set
`GLADE_VISUALFORCE_HTML_USER_ID` to use another local `User` Id.

## Plugin actions and findings

The extension reads installed and linked plugins through:

```bash
glade plugins list --json
```

Installed plugins may declare editor actions for Start Here, Tests, Data
Browser, Debug, or Plugins views. Linked local plugins work the same way
after `glade plugins link --exec <plugin-executable>` because they appear in
the same installed plugin state as archive or registry installs.

When a plugin action declares `output: "glade.findings.v1"`, the extension can
parse the action stdout and publish the findings into the VS Code Problems
panel. Findings carry severity, message, optional file, line, column, rule id,
and source. Plugin actions that produce artifacts can still write files or URLs
for the user to open from the action result.

## Browser playground

`glade playground` starts a local web UI for quick Apex experiments. It is useful
when you want a DotNetFiddle-style loop: edit class files, write execute
anonymous Apex that calls those classes, run on demand, and inspect cached
output, variables, limits, traces, diagnostics, and org changes.

Pass `--examples` when you want the built-in scratch examples for DML, SOQL,
triggers, relationships, maps, and limit counters:

```bash
glade playground --db .glade/playground/org.sqlite --examples --open
```

Point it at a project when you want to edit that folder directly:

```bash
glade playground --project . --db .glade/playground/org.sqlite --open
```

The foreground project runs as local source for execute-anonymous calls, even
when `sfdx-project.json` declares a namespace. Configured managed package
dependencies still run as dependencies.

Use one or more `--project-ref name=path` flags when you want selectable local
project folders copied into the scratch playground instead of editing the folder
directly. Project references are available only in the managed scratch
workspace, not when `--project` is used. Built-in examples are hidden while
project references are configured. Project references skip dot files and dot
directories, clear the copied SFDX namespace so classes run as local source, and
treat only `seed.json` as playground data.

Keyboard shortcuts in the web UI:

- `Cmd/Ctrl+Enter`: run execute anonymous.
- `Cmd/Ctrl+S`: save the active file.
- `Cmd/Ctrl+K`: open the command palette.
- `Cmd/Ctrl+Shift+R`: reset the local org.

The playground uses the same local compiler, project runtime registration, VM,
and storage layers as CLI execution. It is a browser-first editor loop, not a
hosted service.

## Offline debug log analysis

`glade debug` reads local Salesforce debug logs and adds useful, offline-only
post processing:

- `parse` prints structured log entries.
- `profile` converts measured log lines into the runtime profile format.
- `explain` adds conservative source annotations for log-backed evidence.
- `editor` builds the JSON map used by VS Code Apex Log intelligence.
- `repro` emits a best-effort Apex test class from the same log evidence.
- `replay` emits dry-run anonymous Apex for VS Code log replay.

Try these command lines from a project with matching `.cls` files:

```bash
glade debug parse --log logs/apex-debug.log
glade debug profile --log logs/apex-debug.log
glade debug explain --log logs/apex-debug.log --project .
glade debug explain --log logs/apex-debug.log --project . --json
glade debug editor --log logs/apex-debug.log --project . --json
glade debug repro --log logs/apex-debug.log --project . > repro.apex
glade debug replay --log logs/apex-debug.log --project . --json
# Set this to a replayable entry index from the editor map for your log.
entry_index=2
glade debug replay --log logs/apex-debug.log --project . --entry-index "$entry_index" --json
```

Matching is conservative. `explain` will rank candidates by confidence and keep
the strongest links only. Confidence below `0.50` stays in JSON for tooling, but
text output keeps the default threshold.

`repro` uses the same annotations, SOQL object names, equality filters, DML row
counts, code-unit entries, and exception stack frames. It writes Apex to
stdout. After reviewing the generated Apex, save it in the project as a
`.cls` file with the same name as the generated class.

`editor` returns folding ranges, outline symbols, hovers, source links,
semantic tokens, diagnostics, variables, and replay frames. VS Code uses that
map for `.apexlog` and `.apex.log` files. Downloaded `.log` or `.txt` files can
be switched with `Glade: Treat Current File as Apex Log` when they contain
Salesforce debug-log events. The editor can go to source for classes, methods,
source-line events, variables, SOQL objects, SOQL fields, and DML objects when
local source or metadata proves the target. If it cannot prove a variable
source declaration, it links back to the nearest runtime `VARIABLE_SCOPE_BEGIN`
entry in the log.

`replay` uses the same evidence to build anonymous Apex for a dry-run local
debug session. VS Code exposes it as `Glade: Replay Apex Debug Log` from Apex
Log editors. `Glade: Replay From Log Frame` passes `--entry-index` for the
selected source-backed frame. Replay can stop on normal Apex breakpoints once
the generated setup reaches the inferred entry point.

Capture enough log detail for replay and editor navigation:

- Apex Code: FINEST.
- Apex Profiling: FINE.
- Callout: INFO.
- Database: FINE.
- System: DEBUG.
- Validation: INFO.
- Visualforce: INFO.
- Workflow: INFO.
- NBA, Wave, and other feature categories: NONE unless that feature is on the path.

The minimum useful trace is Apex Code: FINE, Apex Profiling: INFO, Database:
INFO, System: DEBUG, Validation: INFO, and Workflow: INFO. Variable navigation
and frame replay degrade below Apex Code: FINEST because variable scope,
assignment, and source-line events may be missing. SOQL and DML links degrade
below Database: INFO. Limit folding and profiling degrade below Apex Profiling:
INFO.

Avoid setting every category to FINEST. Oversized logs lose the trail when the
platform truncates them.

## VS Code tasks

Create `.vscode/tasks.json` in a Salesforce project to run the same checks that
CI and terminal workflows use. These commands run against local source; they do
not require a Salesforce org.

```json
{
  "version": "2.0.0",
  "tasks": [
    {
      "label": "glade: check",
      "type": "shell",
      "command": "glade",
      "args": ["check", "--project", "${workspaceFolder}"],
      "group": "build",
      "problemMatcher": []
    },
    {
      "label": "glade: test",
      "type": "shell",
      "command": "glade",
      "args": ["test", "--project", "${workspaceFolder}", "--json"],
      "group": "test",
      "problemMatcher": []
    },
    {
      "label": "glade: test changed since origin/main",
      "type": "shell",
      "command": "glade",
      "args": [
        "test",
        "changed",
        "--project",
        "${workspaceFolder}",
        "--since",
        "origin/main",
        "--json"
      ],
      "group": "test",
      "problemMatcher": []
    },
    {
      "label": "glade: watch tests",
      "type": "shell",
      "command": "glade",
      "args": [
        "test",
        "--project",
        "${workspaceFolder}",
        "--daemon",
        "--watch",
        "--debounce",
        "750ms"
      ],
      "isBackground": true,
      "problemMatcher": []
    },
    {
      "label": "glade: test serve",
      "type": "shell",
      "command": "glade",
      "args": ["test", "serve", "--project", "${workspaceFolder}"],
      "isBackground": true,
      "problemMatcher": []
    },
    {
      "label": "glade: diagnostics once",
      "type": "shell",
      "command": "glade",
      "args": [
        "lsp",
        "--project",
        "${workspaceFolder}",
        "--diagnostics-once"
      ],
      "problemMatcher": []
    }
  ]
}
```

## VS Code debug launch examples

`glade dap`, `glade exec --debug`, and `glade test --debug` speak Debug Adapter
Protocol over stdio. `glade dap --project .` starts a standalone adapter that
accepts `initialize`, `launch`, breakpoints, stepping, variable inspection, and
disconnect. Use the contrib VS Code extension or a stdio-capable DAP client.
A test launch requires both `className` and `methodName`; DAP launches one
program or test method rather than a whole class or suite.

```json
{
  "version": "0.2.0",
  "configurations": [
    {
      "name": "Glade: debug one test method",
      "type": "glade",
      "request": "launch",
      "project": "${workspaceFolder}",
      "source": "${input:testMethod}();",
      "className": "${input:testClass}",
      "methodName": "${input:testMethod}",
      "dbPath": "${workspaceFolder}/.glade/envs/dev.sqlite"
    },
    {
      "name": "Glade: debug anonymous Apex",
      "type": "glade",
      "request": "launch",
      "source": "${input:anonymousApex}",
      "project": "${workspaceFolder}",
      "dbPath": "${workspaceFolder}/.glade/envs/dev.sqlite"
    }
  ],
  "inputs": [
    {
      "id": "testClass",
      "type": "promptString",
      "description": "Apex test class"
    },
    {
      "id": "testMethod",
      "type": "promptString",
      "description": "Apex test method"
    },
    {
      "id": "anonymousApex",
      "type": "promptString",
      "description": "Anonymous Apex to run",
      "default": "System.debug('hello from glade');"
    }
  ]
}
```

## Warm test service

The internal `testdaemon` package keeps project load, schema, type index, and
the affected-test **reference graph** warm for repeated editor and watch loops.

`glade test serve` runs a persistent unix-socket server that warms the runtime
once and serves later `glade test` invocations over `.glade/test/serve.sock`.
Client runs auto-connect when the socket is reachable. Use `--connect` to
require the server or `--no-serve` to force a local build.

`glade test --daemon` keeps the same warm index in-process for a single long
`--watch` or changed-test session:

- `RunFilter(filter)` runs a focused test selection against the warm index.
- `RunChangedSince(ref)` uses git file changes and affected-test selection, with
  the conservative full-run fallback when impact is broad (triggers, schema, or
  a changed class no test reaches).
- `Reload()` refreshes the full project state and rebuilds the reference graph
  when incremental impact is not safe to infer.

On each change the daemon refreshes the graph incrementally: a modified file is
re-scanned on its own, while an added or deleted file triggers a full rebuild so
cross-file edges are never missed. Selection then walks the graph's reverse
edges to find every test that transitively reaches the changed types. See
`docs/LOCAL_TESTING.md` for the user-facing workflow and event examples.

Use `glade test serve` when separate CLI invocations should stay warm. Use
`glade test --daemon --watch` when one long process should avoid reloading the
project.

For the common local workflow, use `glade test changed` to select tests affected
by changed Apex and metadata dependencies:

```bash
git fetch origin main
glade test serve --project .
glade test changed --project . --since origin/main --json --no-progress
```

## Test startup cache

Eligible `glade test` modes persist warmed org and compiled runtime state in
`.glade/test/startup.meta.json` plus a hashed `startup.payload.<sha256>.gob`.
The exact semantic result cache is separate under `.glade/semantic/`.

See **[TEST_STARTUP_CACHE.md](TEST_STARTUP_CACHE.md)** for when the cache is
created, how freshness checks work, limitations that can leave a stale cache
in place, and how `glade test serve` interacts with the on-disk file.

```bash
glade test clear-cache --project .
glade test --project . --no-cache --class RefinementServiceTest
```

`clear-cache` removes the project-local startup and semantic caches.
`--no-cache` bypasses both for one run. Restart `glade test serve` after
`clear-cache` if the server was already running.

## DAP startup cache

`glade dap` persists startup state in `.glade/dap/startup.json`. That cache keeps
the warmed project index and org state between launches so large projects can start
faster.

The cache is auto-invalidated when relevant source files, config files, or package
root directories change. To force a full rebuild, remove the cache directory:

```bash
rm -rf .glade/dap
```

The current DAP server supports initialize, launch, attach, breakpoints,
continue, pause, next, step-in, step-out, stack trace, scopes, variables,
evaluate, watch expressions, and disconnect. Live VM pause hooks stop before
statements at breakpoints and step through method calls.

## LSP wiring

`glade lsp --project <root>` runs an LSP server over stdio. The VS Code extension
starts it only when `glade.enableLsp` is `true`, so Problems diagnostics need that
setting. Other clients start it themselves. Configure editor
clients to start that command from the workspace root and treat `*.cls` and
`*.trigger` files as Apex. The current server provides initialize/shutdown,
incremental text document sync, open-buffer parse diagnostics, project
diagnostics shaped like `glade check`, test-result diagnostics from stack frames,
document and workspace symbols, semantic tokens, definition, references, rename,
hover, and completion for Apex symbols, schema fields, and keywords from the
project index.

```json
{
  "command": "glade",
  "args": ["lsp", "--project", "${workspaceFolder}"],
  "filetypes": ["apex", "cls", "trigger"],
  "rootPatterns": ["glade.yml", "sfdx-project.json"]
}
```

## CLI code intelligence

`glade inspect definition` and `glade inspect references` expose the same
project code-intelligence graph for scripts, editor tasks, and quick terminal
checks.

```bash
glade inspect definition --project . --symbol RefinementService
glade inspect definition --project . --file force-app/main/default/classes/RefinementService.cls --line 6 --column 13
glade inspect references --project . --symbol RefinementService.createFileRow --json
glade inspect references --project . --symbol RefinementService.createFileRow --include-declaration
glade refactor rename --project . --symbol RefinementService --to FileRefinementService --dry-run
glade schema import describe --input reports/org-describe.json --project-cache .
```

Text output prints a Definition or References block with project-relative files.
JSON output uses the standard CLI envelope with `command`, `status`, and `data`.
`glade refactor rename` uses the same graph for conservative dry-run and write
plans. `schema import describe --project-cache` turns captured describe JSON into
offline symbol cache data under `.glade/symbols`.

For a one-shot diagnostics check without starting a long-lived language client,
run:

```bash
glade lsp --project . --diagnostics-once
```

## Watch and reports

Watch mode emits newline-delimited JSON events for editor and test UI consumers.
Every watch event includes `schemaVersion: 1`, `event`, and `time`. Run events
always include `runId`; `watch.run_started` always includes `testClasses` as an
array, empty for the initial all-test run.

```bash
glade test --project . --watch --debounce 750ms --watch-backend auto
```

For CI or editor tasks that need a single machine-readable run, use:

```bash
glade test --project . --json --no-progress
glade test changed --project . --since origin/main --json --no-progress
mkdir -p reports
glade test --project . --junit reports/glade-junit.xml
glade check --project . --json --no-progress
```

Trace analysis stays native to `glade`:

```bash
mkdir -p reports
glade exec --trace reports/trace.json 'System.debug(1);'
glade profile analyze reports/trace.json
glade profile analyze reports/trace.json --json
glade profile analyze reports/trace.json --format pprof > reports/trace.pb.gz
```

The Markdown, JSON, and pprof-compatible reports include hot events, category
counts, runtime sections, and governor/resource summaries.

## Salesforce-style debug log

For a log that reads like the platform's Developer Console output — and to
compare glade against a real org running the same code — emit a
Salesforce-style debug log:

```bash
glade exec --debug-log reports/apex.log 'System.debug('"'"'hi'"'"'); Integer x = 1;'
glade exec --debug-log raw 'System.debug('"'"'hi'"'"');'   # write raw log to stdout
```

The log uses the familiar `HH:MM:SS.mmm (nanos)|EVENT|details` format with
`EXECUTION_STARTED`, `CODE_UNIT_STARTED`, `USER_DEBUG`, `SOQL_EXECUTE_BEGIN/END`,
`DML_BEGIN/END`, `FATAL_ERROR`, and a `CUMULATIVE_LIMIT_USAGE` block. It is
structurally faithful rather than byte-identical: high-signal events in true
execution order. Capture the same anonymous Apex's org log and diff the two to
confirm glade matches the platform.

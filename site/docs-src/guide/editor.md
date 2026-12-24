---
description: Install the VS Code extension, set a breakpoint and step through an Apex test on your own computer.
pageType: guide
canonicalTask: /guide/editor
---

# Debug in VS Code

1. Install the extension: `glade editor install vscode --force`. It comes with Glade and needs the `code` command on your path.
2. Open your project in VS Code and click beside a line number to set a breakpoint.
3. Open the test class and click **Debug Local Test** above the test.

The test stops at your breakpoint. Look at your variables, then step or continue. Glade buttons say "Local", so you can tell them from Salesforce's own. Using Cursor or Windsurf? Add `--editor cursor` or `--editor windsurf`.

## Install and check {#install}

```bash
glade editor install vscode --force
glade editor doctor vscode
code --list-extensions --show-versions
```

The first command prints `installed vscode extension:` and the file it installed. `doctor` checks that the editor command and the extension file exist; it does not ask the editor what is installed, so look for `glade.vscode-glade@` in the list. Then reload the window and run `Glade: Open Home`. It should show your project folder.

The extension ships inside a Glade release (`share/glade/editor/vscode-glade.vsix`). It is not on the Marketplace or Open VSX.

## Run tests from the editor {#run-tests}

Tests appear under **Glade Apex** in the Testing view. Click **Run Local Test** above a class or method, or use Test Explorer. `Glade: Run Changed Local Tests` runs what your branch affects.

![VS Code showing Glade local test CodeLens](/help/screenshots/run-one-apex-test-02-codelens.png)

*The screenshots show an example project; yours will differ.*

## What the buttons run {#commands}

| Action | Command |
| --- | --- |
| Run one test | `glade test --project <root> --json --class <name> --method <name>` |
| Run changed tests (also a Start Here row, **Run changed tests**) | `glade test changed --project <root> --since origin/main --json` |
| Warm watch | `glade test --project <root> --daemon --watch` |
| Debug | `glade dap --project <root> --db <database>` |
| Anonymous Apex | `glade exec --project <root> --db <database>` |
| Find plugin actions | `glade plugins list --json` |

## Breakpoints {#breakpoints}

In the [sample](/get-started#no-project-handy), set a breakpoint on line 4 of `CaseService.cls`, `insert ticket;`, and debug `CaseServiceTest.savesCaseStatus`. It stops there with `status` and `ticket.Status` both `New`.

![VS Code showing an Apex gutter breakpoint](/help/screenshots/debug-apex-vscode-01-breakpoint.png)

![VS Code showing the Glade debug toolbar](/help/screenshots/debug-apex-vscode-02-debug-toolbar.png)

Step Over, Variables, Watch and Call Stack work as usual. Debug Console and the Glade output channel hold the logs.

![VS Code showing Run and Debug during local Apex debug](/help/screenshots/debug-apex-vscode-03-variables.png)

Debugging from Test Explorer works the same way: set the breakpoint, then start the debug action on the test.

![VS Code Run and Debug showing variables from a local Apex test](/help/screenshots/run-one-apex-test-03-test-explorer.png)

## A breakpoint is not hit {#a-breakpoint-is-not-hit}

Stop at the first fix:

1. Run the test without the debugger: `glade test --class MyTest`. If no test runs, fix that first.
2. Read any failure. Code after a failed assertion never runs.
3. Move the breakpoint to a line that executes, not a blank line, comment, declaration or a branch the test skips.
4. Check that the file is a `.cls` or `.trigger` inside a package directory in `sfdx-project.json`.
5. Check that the active data environment is the one the test expects.

A breakpoint inside a hosted-only path needs Salesforce.

## Problems view {#diagnostics}

Set `glade.enableLsp` to `true` in workspace settings and reload to see Glade diagnostics in Problems. It is off by default so it does not compete with Salesforce's language server. Without it, run `glade check` in the terminal.

## Data, plugins and other views {#views}

The Glade icon in the Activity Bar opens Start Here, Data Environments, Data Browser and Apex & SOQL. Start Here shows the project root, data environment, test state and recent commands. The status bar shows the active data environment and the last command; click it to switch data, run changed tests, manage plugins or open the output. Anonymous Apex and debugging use the active environment; see [local data](/guide/workflows/local-data#select-environment) and [anonymous Apex](/guide/playground#in-vs-code).

The default environment is `dev`, in `.glade/envs/dev.sqlite`. Add named ones in workspace settings:

```json
{
  "glade.environments": [
    { "name": "dev", "dbPath": ".glade/envs/dev.sqlite" },
    { "name": "refinement-review", "dbPath": ".glade/envs/refinement-review.sqlite" }
  ],
  "glade.activeEnvironment": "refinement-review"
}
```

[Plugins](/guide/plugins) can add actions to these views. Findings in the `glade.findings.v1` format show up in Problems.

## Profile a debug log {#profile-a-debug-log}

`glade debug profile` reads a Salesforce debug log, or a local one. Logs can hold data you should not keep, so check them first.

```bash
glade debug profile --log <debug-log> --format markdown
glade debug profile --log <debug-log> --json > reports/apex-debug-profile.json
```

To try it, save this as `sample.log`:

```text
64.0 APEX_CODE,DEBUG;APEX_PROFILING,INFO;DB,INFO;SYSTEM,DEBUG
12:00:00.0 (1000000)|EXECUTION_STARTED
12:00:00.0 (2000000)|CODE_UNIT_STARTED|[EXTERNAL]|BatchRun.run()
12:00:00.0 (3000000)|SOQL_EXECUTE_BEGIN|[12]|Aggregations:0|SELECT Id, Name FROM Account
12:00:00.0 (9000000)|SOQL_EXECUTE_END|[12]|Rows:200
12:00:00.0 (10000000)|DML_BEGIN|[20]|Op:Update|Type:Account|Rows:200
12:00:00.0 (310000000)|DML_END|[20]
12:00:00.0 (311000000)|USER_DEBUG|[22]|DEBUG|done
12:00:00.0 (312000000)|CUMULATIVE_LIMIT_USAGE
12:00:00.0 (312000001)|LIMIT_USAGE_FOR_NS|(default)|
  Number of SOQL queries: 1 out of 100
  Number of query rows: 200 out of 50000
  Number of DML statements: 1 out of 150
  Number of DML rows: 200 out of 10000
  Maximum CPU time: 12 out of 10000

12:00:00.0 (313000000)|CODE_UNIT_FINISHED|BatchRun.run()
12:00:00.0 (314000000)|EXECUTION_FINISHED
```

`glade debug profile --log sample.log --format markdown` prints, in part:

```text
SOQL: 1 queries / 200 rows

DML: 1 statements / 200 rows

CPU: 12 ms

## Hot events

| Rank | Event | Category | Count | Rows | Duration ms | Source offsets |
| --- | --- | --- | ---: | ---: | ---: | --- |
| 1 | `SELECT Id, Name FROM Account` | `apex.soql` | 1 | 200 | 0 | [] |
| 2 | `apex.debug` | `apex.debug` | 1 | 0 | 0 | [] |
| 3 | `apex.dml.update` | `apex.dml` | 1 | 200 | 0 | [] |
```

A high `Count` on one query usually means a query in a loop: fix that first.

For a local run, record a trace and convert it (this is a different command from `debug profile`):

```bash
glade exec --project . --trace reports/trace.json "System.debug(1);"
glade profile analyze reports/trace.json --format pprof
```

A local trace shows only what ran locally. Profile hosted failures from a Salesforce log.

## When something is missing {#common-setup-failures}

- **No project:** open the folder that has `sfdx-project.json`, then run `glade doctor`.
- **Extension missing or old:** run the install command again with `--force` and reload.
- **No tests:** check that your test classes are inside a package directory, then run `Glade: Refresh`.
- **VS Code cannot find `glade`:** run `glade editor doctor vscode` in a terminal where `glade version` works, and restart VS Code after changing `PATH`.

## Other editors {#other-editors}

`glade dap` is the debug adapter and `glade lsp` the language server: see [Editor protocols](/reference/editor-protocols). To work on the extension itself, see the [contributor notes](/maintainer/editor-extension).

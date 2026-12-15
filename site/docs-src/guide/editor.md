---
pageType: guide
canonicalTask: /guide/editor
---

# Use Glade in VS Code

<div class="docs-intro">
  <p class="docs-intro-eyebrow">Task guide</p>
  <p>Install the bundled extension, confirm project discovery, run one local Apex test, navigate a diagnostic, and start a debug session.</p>
</div>

Glade uses the same parser, semantic checks, VM, storage, test runner, LSP, and
DAP as the CLI. Glade actions stay local; Salesforce actions stay org-backed.

The git examples assume `origin/main` is your intended base ref and is available
locally. Substitute the correct existing ref for your repository before running
changed-test or refactor commands.

## Before you start

CLI prerequisites:

- Install Glade and confirm `glade version`.
- Open a Salesforce DX project with `sfdx-project.json`.
- Run `glade doctor --project .` successfully.

Extension prerequisites:

- An editor command on your `PATH`: `code` for VS Code, `cursor` for Cursor, or
  `windsurf` for Windsurf. The check below reports a missing command.
- A Glade release install. The extension ships inside it; there is no
  Marketplace step.

The steps below use the Case sample from the
[Quickstart](/guide/quickstart#sample-project): open
`case-status` in VS Code. Any Salesforce DX project works
the same way.

## VS Code extension

Pick your editor. Cursor and Windsurf use the same bundled VSIX as VS Code.
Install, then check:

::: code-group

```bash [VS Code]
glade editor install vscode --force
glade editor doctor vscode
code --list-extensions --show-versions
```

```bash [Cursor]
glade editor install vscode --editor cursor --force
glade editor doctor vscode --editor cursor
cursor --list-extensions --show-versions
```

```bash [Windsurf]
glade editor install vscode --editor windsurf --force
glade editor doctor vscode --editor windsurf
windsurf --list-extensions --show-versions
```

:::

Expected: installation prints `installed vscode extension`. The doctor command
checks the selected editor command and the bundled VSIX; it does not query the
editor's installed-extension list. Confirm that
`code --list-extensions --show-versions` includes `glade.vscode-glade@` followed
by its installed version. For Cursor or Windsurf, use that editor's CLI.

The extension is distributed in the release archive at
`share/glade/editor/vscode-glade.vsix`, not through a promised Marketplace or
Open VSX listing. Installing the VSIX does not require a particular theme or
a clean profile. Reload the editor after installation and confirm that
`Glade: Open Home` works.

## 1. Confirm the workspace

Open the Glade Activity Bar and run the `Glade: Open Home` command. Start Here
should show the Salesforce DX project root, active local data environment, test
state, and recent command status.

If the wrong root appears, open the folder that contains `sfdx-project.json`
and rerun `glade doctor --project .` in the integrated terminal.

## 2. Run one local test

Local Apex tests appear under `Glade Apex` in the native VS Code Testing view.
Use Test Explorer or a `Local` CodeLens action. In the sample, open
`CaseServiceTest.cls` and select `Run Local Test
CaseServiceTest.savesCaseStatus`. Focused runs call:

```bash
glade test --project PROJECT_ROOT --json --class CLASS_NAME --method METHOD_NAME
```

![VS Code Apex editor showing Glade Run Local Test CodeLens actions](/help/screenshots/run-one-apex-test-02-codelens.png)

*Screenshot from a separate example project; your sample shows `CaseServiceTest` instead.*

Expected: the test node shows pass or fail status and Glade Output includes the
selected class, method, and local result. Changed and warm-watch runs use:

```bash
glade test changed --project PROJECT_ROOT --since origin/main --json
glade test --project PROJECT_ROOT --daemon --watch
```

To run changed tests from the editor, use the
Start Here row **Run changed tests** or the command `Glade: Run Changed Local Tests`.

## 3. Navigate a diagnostic

Diagnostics reach the Problems view through the optional Glade language
server. Set `glade.enableLsp` to `true` in workspace settings, reload the
window, and open an Apex file. Select a Glade entry in Problems to open its
file and source location. Without the language server, run
`glade check --project .` in the integrated terminal.

## 4. Start a debug session

Set a breakpoint in the normal editor gutter, then choose a local debug action
from Test Explorer, CodeLens, or Apex & SOQL. In the sample, click the gutter
beside line 4 of `CaseService.cls` (`insert ticket;`), then select
`Debug Local Test CaseServiceTest.savesCaseStatus` in
`CaseServiceTest.cls`. Anonymous and test debugging use
the active local data environment:

```bash
glade dap --project PROJECT_ROOT --db ACTIVE_DB
```

Expected: VS Code Run and Debug stops at a supported breakpoint and exposes
stack, variables, and debug-console state. See [Debug Apex](/guide/workflows/debug-apex)
for the task path and [DAP reference](/reference/dap) for protocol details.

![VS Code Run and Debug showing local variables at an Apex breakpoint](/help/screenshots/run-one-apex-test-03-test-explorer.png)

## Run beside Salesforce extensions

Glade does not replace Salesforce extensions, org-backed CodeLens, or
language-server ownership. Glade CodeLens labels include `Local`, such as
`Run Local Test`, so they stay distinct from org-backed entries. The Glade
language server is off by default.

## Native VS Code surfaces

The extension uses one Glade Activity Bar item and native VS Code surfaces:

- **Start Here / Glade Home** for run, data, debug, Salesforce, and ship actions.
- **Tests** and native Test Explorer for focused, changed, failed, and watch runs.
- **Data Environments** and **Data Browser** for named SQLite-backed state.
- **Apex & SOQL** for supported local snippets and queries.
- **Problems**, the normal editor gutter, and Run and Debug for diagnostics and breakpoints.

The Status Bar summarizes the active data environment and last local command.
Click it to switch data, run changed tests, manage plugins, or open output.

## Local data

The default environment is `dev` at `.glade/envs/dev.sqlite`. Add named
environments in workspace settings:

```json
{
  "glade.environments": [
    { "name": "dev", "dbPath": ".glade/envs/dev.sqlite" },
    { "name": "refinement-review", "dbPath": ".glade/envs/refinement-review.sqlite" }
  ],
  "glade.activeEnvironment": "refinement-review"
}
```

Anonymous Apex persists successful DML to the active environment:

```bash
glade exec --project PROJECT_ROOT --db ACTIVE_DB --log-out reports/exec.log "insert new Account(Name='Refine 02', AccountNumber='F-101');"
```

## Plugin actions and findings

The extension reads installed and linked plugins through:

```bash
glade plugins list --json
```

Installed plugins may add actions to Start Here, Tests, Data Browser, Debug, or
Plugins. `glade.findings.v1` output appears in VS Code Problems with severity,
message, source location, rule id, and source.

## Common setup failures

- **No project:** open the folder containing `sfdx-project.json`, then run `glade doctor --project .`.
- **Extension missing or stale:** run `glade editor install vscode --force`, then reload the window.
- **No tests:** confirm Apex test classes are inside a configured package directory.
- **No breakpoint hit:** use a supported local test or anonymous Apex path and check the active data environment.
- **No local diagnostics:** set `glade.enableLsp=true` only when you want the optional Glade language server.

See [Troubleshoot Glade](/help/troubleshooting) for symptom-first recovery.

## Reference and development

- [LSP reference](/reference/lsp) covers invocation, capabilities, configuration, and logs.
- [DAP reference](/reference/dap) covers launch behavior, breakpoints, and limits.
- [Develop and package the VS Code extension](/maintainer/editor-extension) is contributor-only.
- [Preview LWC locally](/guide/workflows/lwc-preview) and [Preview Visualforce locally](/guide/workflows/visualforce-preview) remain separate browser workflows.

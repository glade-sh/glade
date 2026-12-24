---
description: Connect an editor to Glade with the debug adapter (DAP) and language server (LSP).
pageType: reference
canonicalTask: /reference/editor-protocols
---

# Editor protocols

For people building editor support. To debug in VS Code, use [Debug in VS Code](/guide/editor). These describe the local implementation, not Salesforce parity.

## Debug adapter (DAP) {#debug-adapter}

### Invocation

Start the debug adapter over stdio for a project and optional local database:

```bash
glade dap --project .
glade dap --project . --db .glade/envs/dev.sqlite
```

The VS Code extension launches the same adapter for test, CodeLens, and
anonymous Apex debug actions.

### Launch configuration

The bundled extension registers the `glade` debug type. This `launch.json`
entry debugs anonymous Apex against the [sample](/get-started#no-project-handy):

```json
{
  "type": "glade",
  "request": "launch",
  "name": "Glade: Debug createCase",
  "project": "${workspaceFolder}",
  "source": "CaseService.createCase('New');"
}
```

Launch arguments the adapter reads:

| Argument | Meaning |
| --- | --- |
| `project` or `projectRoot` | Project root. Falls back to `--project`. Send an absolute path. |
| `source`, `anonymousBody`, or `program` | Anonymous Apex to run. `program` may also be a file path or a bare name, which becomes `name();`. One of the three is required. |
| `className`, `methodName` | Run as a test context. The extension sets both when it debugs a test method. |
| `dbPath` | SQLite local org. Falls back to `--db`. |

`attach` is handled the same way as `launch`.

### Protocol messages

A client that speaks DAP directly sends `initialize`, `setBreakpoints`,
`launch`, then `configurationDone`. The adapter answers `initialize` with:

```json
{"supportsConfigurationDoneRequest":true,"supportsCancelRequest":true,"supportsSetVariable":false,"supportsStepBack":false,"supportsRestartRequest":false}
```

| Request | Notes |
| --- | --- |
| `initialize`, `configurationDone`, `disconnect`, `cancel` | `initialized` is sent after `initialize`; `disconnect` sends `terminated`. |
| `launch`, `attach` | See launch arguments above. |
| `setBreakpoints` | Line breakpoints, optional column. Any line above 0 is reported `verified`; the adapter does not check the line against the source. |
| `threads`, `stackTrace`, `scopes`, `variables` | Locals, statics, and trigger context; `variables` pages with `start` and `count`. |
| `evaluate` | Debug-console evaluation. |
| `continue`, `next`, `stepIn`, `stepOut`, `pause` | Live control; a `stopped` event follows a pause. |

Other requests fail with `unsupported command`. Exception breakpoints,
conditional breakpoints, and data breakpoints are not offered.

A breakpoint matches a statement when the breakpoint's `source.path` and the
statement's file path end in the same relative path, so send an absolute
`project`.

### Breakpoint and state model

- Breakpoints come from the normal VS Code Apex editor gutter.
- Supported local test and anonymous Apex paths can stop at source breakpoints.
- Stack frames, variables, and debug-console evaluation use local runtime state.
- The active data environment supplies local SObjects and DML state.

### Limits

Glade does not replace Salesforce replay debugging, org logs, hosted service
engines, or exact production governor accounting. A breakpoint in an unsupported
hosted path requires Salesforce.

For the VS Code steps and breakpoint checks, see [Debug in VS Code](/guide/editor).

## Language server (LSP) {#language-server}

### Invocation

Start the Language Server Protocol process over stdio:

```bash
glade lsp --project .
```

Run one diagnostics pass without a long-lived client:

```bash
glade lsp --project . --diagnostics-once
```

Both forms write `Content-Length` framed JSON-RPC to stdout. With
`--diagnostics-once`, the process writes one `textDocument/publishDiagnostics`
batch per file that has diagnostics and exits 0. A clean project writes nothing.

### Initialize response

The server reads no `initializationOptions`. It reports these capabilities and
`serverInfo.name` of `glade`:

| Capability | Value |
| --- | --- |
| `textDocumentSync` | Open and close, incremental changes, save without text |
| `documentSymbolProvider` | `textDocument/documentSymbol` |
| `workspaceSymbolProvider` | `workspace/symbol` |
| `hoverProvider` | `textDocument/hover` |
| `completionProvider` | `textDocument/completion`, trigger characters `.` and `_`, no resolve |
| `definitionProvider` | `textDocument/definition` |
| `referencesProvider` | `textDocument/references` |
| `renameProvider` | `textDocument/prepareRename` and `textDocument/rename` |
| `semanticTokensProvider` | `textDocument/semanticTokens/full`; token types `class`, `interface`, `enum`, `method`, `property`, `variable`, `event`; no modifiers |

Not offered: code actions, formatting, signature help, code lens, folding, and
pull diagnostics.

### Notifications

| Direction | Method | Behavior |
| --- | --- | --- |
| Client to server | `textDocument/didOpen`, `didChange`, `didSave`, `didClose` | Update the open buffer and refresh diagnostics. |
| Client to server | `workspace/didChangeWatchedFiles` | Refresh project inputs. |
| Client to server | `$/cancelRequest` | Cancels an in-flight request. |
| Server to client | `textDocument/publishDiagnostics` | Parse errors, then semantic diagnostics with codes such as `GLADESEMA002`. |
| Server to client | `client/registerCapability` | Sent after `initialized` only if the client set `workspace.didChangeWatchedFiles.dynamicRegistration`. Watches `**/*.cls`, `**/*.trigger`, `**/*-meta.xml`, `**/sfdx-project.json`, `**/glade.yml`, `**/.forceignore`, and `**/*.object`. |

A diagnostic carries `severity`, `code`, `source` set to `glade`, and `message`:

```json
{"range":{"start":{"line":3,"character":11},"end":{"line":3,"character":16}},"severity":1,"code":"GLADESEMA013","source":"glade","message":"Variable does not exist: tickt"}
```

### VS Code configuration

The bundled extension keeps the Glade LSP off by default so it does not take
over Salesforce language-server ownership. Set `glade.enableLsp=true` when local
Glade diagnostics are wanted in the workspace.

### Related code-intelligence commands

```bash
glade inspect definition --project . --symbol CaseService.createCase
glade inspect definition --project . --file force-app/main/default/classes/CaseServiceTest.cls --line 5 --column 31
glade inspect references --project . --symbol CaseService.createCase --json
glade inspect references --project . --symbol Account.Name --include-declaration
glade refactor rename --project . --symbol CaseService --to TicketService --dry-run
glade schema import describe --input reports/org-describe.json --project-cache .
```

`glade refactor rename` defaults to a dry-run plan. `schema import describe
--project-cache` writes captured schema symbols under `.glade/symbols`.

### Output and troubleshooting

The server writes protocol messages to stdio. Run `--diagnostics-once` first
when checking project discovery, parser availability, or diagnostic content.
Use `glade doctor --project .` for setup failures and the [error-code
reference](/reference/errors) for stable diagnostics.

### Boundary

The LSP reports supported local project analysis. Live org symbols, deployment,
and Salesforce-hosted language behavior remain Salesforce validation work.

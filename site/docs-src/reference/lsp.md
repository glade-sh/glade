---
pageType: reference
canonicalTask: /guide/editor
---

# LSP reference

<div class="docs-intro">
  <p class="docs-intro-eyebrow">Reference</p>
  <p>Invoke Glade language services, enable the optional VS Code client, and use the project graph from terminal tooling.</p>
</div>

This reference describes the checked local implementation. The download release shown in the header does not establish protocol or Salesforce parity.

## Invocation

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

## Initialize response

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

## Notifications

| Direction | Method | Behavior |
| --- | --- | --- |
| Client to server | `textDocument/didOpen`, `didChange`, `didSave`, `didClose` | Update the open buffer and refresh diagnostics. |
| Client to server | `workspace/didChangeWatchedFiles` | Refresh project inputs. |
| Client to server | `$/cancelRequest` | Cancels an in-flight request. |
| Server to client | `textDocument/publishDiagnostics` | Parse errors, then semantic diagnostics with codes such as `GLADESEMA002`. |
| Server to client | `client/registerCapability` | Sent after `initialized` only if the client set `workspace.didChangeWatchedFiles.dynamicRegistration`. Watches `**/*.cls`, `**/*.trigger`, `**/*-meta.xml`, `**/sfdx-project.json`, `**/glade.yml`, `**/.forceignore`, and `**/*.object`. |

A diagnostic carries `severity`, `code`, `source` set to `glade`, and `message`:

```json
{"range":{"start":{"line":3,"character":4},"end":{"line":3,"character":10}},"severity":1,"code":"GLADESEMA013","source":"glade","message":"method \"createFileRow\" reads unknown variable \"acount\""}
```

## VS Code configuration

The bundled extension keeps the Glade LSP off by default so it does not take
over Salesforce language-server ownership. Set `glade.enableLsp=true` when local
Glade diagnostics are wanted in the workspace.

## Related code-intelligence commands

```bash
glade inspect definition --project . --symbol RefinementService
glade inspect definition --project . --file force-app/main/default/classes/RefinementService.cls --line 6 --column 13
glade inspect references --project . --symbol RefinementService.total --json
glade inspect references --project . --symbol Account.Name --include-declaration
glade refactor rename --project . --symbol RefinementService --to FileRefinementService --dry-run
glade schema import describe --input reports/org-describe.json --project-cache .
```

`glade refactor rename` defaults to a dry-run plan. `schema import describe
--project-cache` writes captured schema symbols under `.glade/symbols`.

## Output and troubleshooting

The server writes protocol messages to stdio. Run `--diagnostics-once` first
when checking project discovery, parser availability, or diagnostic content.
Use `glade doctor --project .` for setup failures and the [error-code
reference](/reference/errors) for stable diagnostics.

## Boundary

The LSP reports supported local project analysis. Live org symbols, deployment,
and Salesforce-hosted language behavior remain Salesforce validation work.

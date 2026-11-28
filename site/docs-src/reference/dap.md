---
pageType: reference
canonicalTask: /guide/workflows/debug-apex
---

# DAP reference

<div class="docs-intro">
  <p class="docs-intro-eyebrow">Reference</p>
  <p>Start the Glade Debug Adapter Protocol process and understand the supported local breakpoint model.</p>
</div>

This reference describes the checked local implementation. The download release shown in the header does not establish protocol or Salesforce parity.

## Invocation

Start the debug adapter over stdio for a project and optional local database:

```bash
glade dap --project .
glade dap --project . --db .glade/envs/dev.sqlite
```

The VS Code extension launches the same adapter for test, CodeLens, and
anonymous Apex debug actions.

## Launch configuration

The bundled extension registers the `glade` debug type. This `launch.json`
entry debugs anonymous Apex against the sample project:

```json
{
  "type": "glade",
  "request": "launch",
  "name": "Glade: Debug createFileRow",
  "project": "${workspaceFolder}",
  "source": "RefinementService.createFileRow('Refine 01', 'F-100');"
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

## Protocol messages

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
statement's file path end in the same relative path. Verified on the sample:
with an absolute `project`, a breakpoint at `RefinementService.cls` line 4
(`insert account;`) stops the launch above with a `stopped` event whose
reason is `breakpoint`.

## Breakpoint and state model

- Breakpoints come from the normal VS Code Apex editor gutter.
- Supported local test and anonymous Apex paths can stop at source breakpoints.
- Stack frames, variables, and debug-console evaluation use local runtime state.
- The active data environment supplies local SObjects and DML state.

## Limits

Glade does not replace Salesforce replay debugging, org logs, hosted service
engines, or exact production governor accounting. A breakpoint in an unsupported
hosted path requires Salesforce.

## Troubleshooting

First run `glade doctor --project .`. Then confirm the selected test or snippet
runs locally without the debugger and that the source path belongs to a configured
package directory. See [Debug Apex](/guide/workflows/debug-apex) for the task
workflow.

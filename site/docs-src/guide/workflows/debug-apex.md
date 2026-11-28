---
pageType: guide
canonicalTask: /guide/workflows/debug-apex
---

# Debug Apex

Use Glade for local breakpoints and profile reports. Use Salesforce logs when
the behavior depends on hosted services.

## Before you start

Run from the project root. Create a `reports` directory if you plan to save log
or profile output. Open VS Code when you want breakpoints through the debug
adapter.

## Stop at a breakpoint

Use the sample from the [Quickstart](/guide/quickstart#sample-project).

1. [Install the bundled extension](/guide/editor) and open
   `glade-sample/workspaces/default` in VS Code.
2. In `RefinementService.cls`, click the gutter beside line 4,
   `insert account;`.
3. In `RefinementServiceTest.cls`, select the CodeLens
   `Debug Local Test RefinementServiceTest.createsAndLabelsFileRow`.

Expected: execution stops on line 4 in `RefinementService.createFileRow`. In
Variables, Locals show:

| Variable | Value |
| --- | --- |
| `name` | `Refine 01` |
| `accountNumber` | `F-100` |
| `account` | `Account:{AccountNumber=F-100, Name=Refine 01}` |

Select Continue to finish the test. [The illustrated walkthrough](/help/debug-apex-vscode)
shows these native editor surfaces.

On your own project, set the breakpoint on a line the test executes and choose
**Debug Local Test** on that test method.

## Other debug tools

For a client that manages DAP itself, start the debug adapter:

```bash
glade dap --project .
```

Profile an anonymous Apex log as Markdown:

```bash
glade debug profile --log reports/anonymous-output.txt --format markdown
```

Write the same profile as JSON:

```bash
glade debug profile --log reports/anonymous-output.txt --json
```

Capture a local native trace and convert it to pprof:

```bash
glade exec --project . --trace reports/trace.json "System.debug(1);"
glade profile analyze reports/trace.json --format pprof
```

## Expected output

The debug adapter waits for an editor session. Profile commands print method
timing, call counts, and source locations when the log or native trace contains
the needed events. JSON and pprof modes are for tools.

## Common wrong turn

Do not profile a hosted-only failure from a local trace and call it complete.
Local traces show supported local execution. Hosted integrations still need a
Salesforce log.

## Deeper reference

- [Debug and profile](/guide/modules#debug-and-profile)
- [Editor and workbench](/guide/modules#editor-and-workbench)
- [Debug with breakpoints](/help/debug-apex-vscode)
- [Anonymous Apex scratch](/help/anonymous-apex-scratch)

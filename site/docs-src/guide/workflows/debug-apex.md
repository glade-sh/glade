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

## Steps

For breakpoints, first [install the bundled extension](/guide/editor), open a
test class, set a gutter breakpoint in the executed path, then choose **Debug
Local Test**. In the [Quickstart sample](/guide/quickstart#sample-project), set
it on line 4 of `RefinementService.cls` and debug
`RefinementServiceTest.createsAndLabelsFileRow`. The editor launches the adapter and displays Variables and Call
Stack when execution stops. [The illustrated walkthrough](/help/debug-apex-vscode)
shows these exact native editor surfaces.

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

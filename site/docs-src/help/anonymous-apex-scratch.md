---
pageType: guide
canonicalTask: /guide/editor
---

# Use anonymous Apex scratch in VS Code

<div class="docs-intro">
  <p class="docs-intro-eyebrow">Task guide</p>
  <p>Open a scratch Apex file, run it locally, and read the generated debug log.</p>
  <ul>
    <li>Open a small scratch editor.</li>
    <li>Run the whole buffer.</li>
    <li>Use the active local DB.</li>
  </ul>
</div>

For the main task path, use [the guide](/guide/editor). This walkthrough keeps the
illustrated steps and recovery details for this interface.

## Before you start

- The [bundled Glade extension](/guide/editor) is installed in VS Code; no particular theme or profile is required.
- The project has an Apex source version. CLI execution preserves it; supported Apex source versions are 62.0–68.0.
- The active Glade local data environment is the one you want to write to.

The screenshots use a clean VS Code profile with Glade, Catppuccin Mocha,
and the Salesforce Apex extension, with unrelated extensions omitted for
capture. That records the illustrated environment; your normal profile and
theme can be used for this task.

## Steps

### 1. Open the scratch buffer

Open the Command Palette (`Cmd+Shift+P` on macOS, `Ctrl+Shift+P` on Windows and Linux) and run `Glade: Open Anonymous Apex Scratch`. Paste a small sample:

```apex
Account row = new Account(Name = 'Scratch row');
insert row;
System.debug([SELECT COUNT() FROM Account]);
```

![VS Code showing an anonymous Apex scratch buffer](/help/screenshots/anonymous-apex-scratch-01-buffer.png)

### 2. Run or debug the Apex

Press `Cmd+Enter` on macOS or `Ctrl+Enter` on Windows and Linux while the scratch buffer has focus. Or run `Glade: Execute Local Anonymous Apex` from the Command Palette. Select a smaller block first when you want to run only part of the buffer. Use `Glade: Debug Local Anonymous Apex` to step through it.

The shortcut works only in the untitled scratch buffer. In a saved `.apex` file, use the Command Palette action.

The same snippet from a terminal, without saving the insert:

```bash
glade exec --project . --dry-run --debug-log - "Account row = new Account(Name = 'Scratch row'); insert row; System.debug([SELECT COUNT() FROM Account]);"
```

Expected: Glade runs local anonymous Apex against the active DB and prints a Salesforce-style debug log. The sample log has `DML_BEGIN|[1]|Op:Insert|Type:Account|Rows:1` and a `USER_DEBUG` line whose value is the account count. The editor run writes to the active DB; `--dry-run` does not.

![VS Code showing an anonymous Apex debug log](/help/screenshots/anonymous-apex-scratch-02-run.png)

## Common wrong turn

If the command says no Salesforce DX project is open, open the project root folder, not a single `.cls` file.

## Next

- [Work with local data environments](/help/local-data-environments)
- [VS Code Extension, LSP, and DAP](/guide/editor)

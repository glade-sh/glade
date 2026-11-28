---
pageType: guide
canonicalTask: /guide/quickstart
---

# Illustrated first check

<div class="docs-intro">
  <p class="docs-intro-eyebrow">Task guide</p>
  <p>Initialize Glade configuration in a Salesforce DX project, prove the local environment, and run the first local check from a terminal.</p>
  <ul>
    <li>Initialize Glade configuration in a Salesforce DX project.</li>
    <li>Run <code>glade doctor --project .</code>.</li>
    <li>Read the first <code>glade check</code> result.</li>
  </ul>
</div>

For the main task path, use [Quickstart](/guide/quickstart). This walkthrough keeps the
illustrated steps and recovery details for this interface.

## Before you start

- You have a terminal open at the Salesforce DX project root.
- `glade version` works in that terminal. If it does not, [install Glade](/guide/installation) first.

## Steps

### 1. Initialize the project

```bash
test -f glade.yml || glade init --project . --yes
glade config validate --project .
glade doctor --project .
```

Expected: `glade.yml` exists and `glade doctor --project .` ends with `Ready.`

In the screenshot, read these lines:

- `Project ✓ SFDX project found`: Glade found `sfdx-project.json`.
- `Parser ✓ ok (tree-sitter)`: the Apex parser works. A `✗` here means a build without CGO or a missing packaged parser.
- `Config ✓ glade.yml`: the file from `glade init` is in place.
- `Ready.`: local Apex prerequisites passed. No test has run yet, and Salesforce was not contacted.

Your `Toolchain` or `LWC tools` and `Runtime` lines differ by install and version.

![Terminal showing glade doctor ready output](/help/screenshots/first-local-check-01-doctor.png)

### 2. Check the project

```bash
glade check --project .
```

Expected: `glade check` exits `0` for clean source or exits `1` with file and line diagnostics.

In the screenshot, `No diagnostics found` is the pass line. `Checked:` counts what was read: Apex types, triggers and objects. A count of `0` for Apex types means Glade did not find your source; see the last row of the table below.

![Terminal showing glade check output](/help/screenshots/first-local-check-02-check.png)

## Failures and next actions

| You see | Meaning | Next action |
| --- | --- | --- |
| `Config ✗ no glade.yml found` and `Setup steps needed.` | `glade.yml` is missing, or you are outside the project | Run `glade init --project . --yes` from the folder holding `sfdx-project.json`, then `glade doctor --project .` again |
| `glade check` exits `1` with `file:line` rows | Source problem Glade can name | Fix the first row. For a stable code such as `GLADESEMA002`, see the [error reference](/reference/errors) |
| `glade check` exits `0` but `Apex types` is `0` | No Apex found in the package directories | Check the `packageDirectories` paths in `sfdx-project.json` |

## Common wrong turn

`glade: command not found` means the install directory is not on `PATH`. Add `~/.local/bin` to `PATH`, restart the terminal, and run `glade version` again.

## Next

- [Run one Apex test locally](/help/run-one-apex-test)
- [Quickstart](/guide/quickstart)

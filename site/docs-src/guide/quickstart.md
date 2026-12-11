---
pageType: tutorial
canonicalTask: /guide/quickstart
outline: [2, 3]
---

# Quickstart

<div class="docs-intro">
  <p class="docs-intro-eyebrow">Tutorial</p>
  <p>Install Glade, initialize one Salesforce DX project, and execute one named local Apex test.</p>
  <ul>
    <li>Run one sample test, break it, and fix it.</li>
    <li>Take the same test to VS Code, a breakpoint, and CI.</li>
    <li>Keep the local result separate from Salesforce validation.</li>
  </ul>
</div>

Packaged releases support macOS and Linux on `amd64` and `arm64`. Use a
terminal with `curl` and a working Python 3. Install the GitHub CLI (`gh`) to
verify release attestations. See [Installation](/guide/installation)
for prerequisites. Both test routes run without a Salesforce login.

## 1. Install and verify

```bash
curl -fsSL https://glade.sh/install.sh | sh
export PATH="$HOME/.local/bin:$PATH"
glade version
```

Expected: `glade version` prints the installed release. If the shell cannot
find Glade in a new terminal, add the default install directory to your shell
configuration.

## Choose a route

<div class="docs-route-grid docs-install-grid">
  <a class="docs-route-card docs-install-card" href="#sample-project"><strong>Try the sample</strong><span>Use the bundled Refinement Service example. No project needed.</span></a>
  <a class="docs-route-card docs-install-card" href="#existing-project"><strong>Use my project</strong><span>Run one test from your own Salesforce DX project.</span></a>
</div>

## Route A: Try the sample {#sample-project}

One sample carries the whole journey: `RefinementServiceTest.createsAndLabelsFileRow`
in the bundled `refinement-service` example. Later guides use the same names.

### 2A. Create the sample project

```bash
glade playground --example refinement-service --once --data-root glade-sample
cd glade-sample/workspaces/default
```

Expected: `Prepared demo project`. The project holds `RefinementService`,
`FileRow` and `RefinementServiceTest` under `force-app/main/default/classes`.
No server starts. `glade examples` lists the other bundled examples.

### 3A. Initialize local project configuration {#_3-initialize-local-project-configuration}

```bash
test -f glade.yml || glade init --project . --yes
glade config validate --project .
glade doctor --project .
```

Expected: initialization creates `glade.yml` without overwriting an existing
file. Doctor identifies the project and parser and ends with `Ready.` Fix the
first failed row before continuing.

### 4A. Check and run one named test

```bash
glade check --project .
glade test --project . --class RefinementServiceTest --method createsAndLabelsFileRow --no-progress
```

Expected:

```text
✓ No diagnostics found
...
1 selected, 1 passed, 0 failed
...
  ✓  RefinementServiceTest.createsAndLabelsFileRow  39ms
```

One row refined.

Add `--json` to read `summary`: `total` and `passed` are `1`, while `failed`,
`errors`, and `unsupported` are `0`. Zero tests is not a successful first-run
result.

### 5A. Break an assertion

Line 7 of `RefinementServiceTest.cls` expects `F-100`. Change it to `F-101`:

```bash
perl -pi -e "s/'F-100', row.AccountNumber/'F-101', row.AccountNumber/" force-app/main/default/classes/RefinementServiceTest.cls
glade test --project . --class RefinementServiceTest --method createsAndLabelsFileRow --no-progress
```

The failed assertion exits `100`. The test output identifies both values.

```text
1 selected, 0 passed, 1 failed
  ✗  RefinementServiceTest.createsAndLabelsFileRow  14ms
  System.AssertException: Assertion Failed: Expected: F-101, Actual: F-100
```

### 6A. Fix it and rerun

```bash
perl -pi -e "s/'F-101', row.AccountNumber/'F-100', row.AccountNumber/" force-app/main/default/classes/RefinementServiceTest.cls
glade test --project . --class RefinementServiceTest --method createsAndLabelsFileRow --no-progress
```

Expected: `1 selected, 1 passed, 0 failed`. `glade test failed` reruns only the last failures.

### 7A. Open the test in VS Code

```bash
glade editor install vscode --force
code .
```

`code` must be on your `PATH`. For Cursor or Windsurf, see
[Use Glade in VS Code](/guide/editor#vs-code-extension).

Open `RefinementServiceTest.cls` and select the CodeLens
`Run Local Test RefinementServiceTest.createsAndLabelsFileRow`. Details:
[Use Glade in VS Code](/guide/editor#2-run-one-local-test).

### 8A. Stop at a breakpoint

In `RefinementService.cls`, click the gutter beside line 4, `insert account;`.
In `RefinementServiceTest.cls`, select `Debug Local Test
RefinementServiceTest.createsAndLabelsFileRow`. Execution stops on that line.
Details: [Debug Apex](/guide/workflows/debug-apex).

### 9A. Run it in CI

Commit the sample as its own repository, then follow
[Run the sample in CI](/guide/ci-artifacts#run-the-sample-in-ci).

## Route B: Use my Salesforce DX project {#existing-project}

### 2B. Enter the project

```bash
cd path/to/salesforce-dx-project
test -f sfdx-project.json
```

Expected: the file check exits `0`. If it fails, move to the directory that
owns `sfdx-project.json`.

### 3B. Initialize and diagnose {#initialize-existing-project}

```bash
test -f glade.yml || glade init --project . --yes
glade config validate --project .
glade doctor --project .
```

Review a new `glade.yml` before committing it. Doctor should identify the
project root, project source API default, parser, optional LWC toolchain, and
local-data state, then end with `Ready.` for Apex check and test.

### 4B. Check and run one project test

Replace `<YourTestClass>` with an `@IsTest` class in your project:

```bash
glade check --project .
glade test --project . --class <YourTestClass> --json --no-progress
```

Choose an existing `@IsTest` class. A clean check exits `0`; a source diagnostic
names its file and line and exits `1`. For the test, require at least one named
method in the result and inspect `failed`, `errors`, and `unsupported` as well
as the process exit code. Steps 5A to 9A work the same on your own test. Run the whole suite only when
that is the intended next step:

```bash
glade test --project .
```

## API versions are separate contracts

| Version axis | Current local contract |
| --- | --- |
| Apex source | 62.0-68.0 |
| Historical Apex source below 62.0 | Unsupported, even if a well-formed version is preserved by the loader |
| HTTP Execute Anonymous admission | Tooling GET 38.0–68.0, Tooling POST 65.0–68.0, native Apex SOAP 38.0–68.0 (legacy SOAP has its own rules) |
| CLI `glade exec` | Preserves the project source version without applying the HTTP gate |
| LWC bundles | 59.0-67.0 supported; compiler also admits 68.0 and defaults unversioned bundles to 68.0 |
| Visualforce | 59.0-67.0 |
| Local HTTP endpoints | 60.0, 65.0, 66.0, 67.0, 68.0; default 65.0 |

The supported window is Apex 62.0-68.0, LWC and Visualforce 59.0-67.0.
A clean check or test on an older project does not make HTTP Execute Anonymous
eligible at that version. An HTTP endpoint version does not change source
semantics. Do not bump project metadata merely to obtain a green result.
Use the [support map](/guide/support-map) for behavior-specific limits.

## What the local result proves

Glade read project files and ran supported behavior in its local runtime. Glade
did not log in to Salesforce, deploy metadata, evaluate org permissions,
contact a hosted service, or prove production parity. Use the
[support map](/guide/support-map) for capability-specific limits. Then retain Salesforce deployment and tests for
final validation.

## Clean up or continue

`glade init` creates only `glade.yml`. Remove the sample with
`rm -r glade-sample` from the directory that holds it. For a kept project,
clear only Glade's project-local test startup cache after a branch switch or
stale result:

```bash
glade test clear-cache --project .
```

- [Run Apex tests](/guide/workflows/apex-tests)
- [Debug Apex](/guide/workflows/debug-apex)
- [Open the same example in the browser workbench](/guide/examples)
- [Execute Apex and SOQL](/guide/playground)
- [Report a reproducible issue](https://github.com/glade-sh/glade/issues)

---
pageType: tutorial
canonicalTask: /guide/quickstart
outline: [2, 3]
---

<script setup>
import LocalTrace from '../../.vitepress/theme/LocalTrace.vue'
</script>

# Quickstart

<div class="docs-intro">
  <p class="docs-intro-eyebrow">Tutorial</p>
  <p>Run the <a href="/">demo’s Case test</a> or your own Apex tests locally without an org login.</p>
</div>

<div class="quickstart-install-targets"><span id="install-for-sample"></span><span id="install-for-project"></span></div>

## 1. Install and verify

On macOS or Linux, use `curl` and Python 3. Check the
[installation requirements](/guide/installation#before-you-start).

```bash
curl -fsSL https://glade.sh/install.sh | sh
export PATH="$HOME/.local/bin:$PATH"
glade version
```

Expected: `glade version` prints the installed release. If the shell cannot
find Glade in a new terminal, add the default install directory to your shell
configuration. If installation stops, see [installer troubleshooting](/help/troubleshooting#the-installer-stops).

<nav class="quickstart-install-return" aria-label="Continue after installing Glade">
  <a class="quickstart-return-sample" href="#_2a-open-the-sample-project">Continue with the Case sample</a>
  <a class="quickstart-return-project" href="#_2b-enter-the-project">Continue with my project</a>
</nav>

## Choose a route

<div class="docs-route-grid docs-install-grid">
  <a class="docs-route-card docs-install-card" href="#sample-project"><strong>Try the sample</strong><span>Download the Case project and run one test.</span></a>
  <a class="docs-route-card docs-install-card" href="#existing-project"><strong>Use my project</strong><span>Run one test from your own Salesforce DX project.</span></a>
</div>

## Route A: Try the sample {#sample-project}

New to Glade? [Install and verify Glade](#install-for-sample) before downloading the sample.

### 2A. Open the sample project

Download [case-status.zip](/case-status.zip) and open a terminal in the download directory.

```bash
unzip case-status.zip
cd case-status
```

The classes are in `force-app/main/default/classes/`.

### 3A. Verify the project {#_3-initialize-local-project-configuration}

The archive includes `glade.yml` and a Salesforce DX project at API 65.0.

```bash
test -f glade.yml || glade init --project . --yes
glade config validate --project .
glade doctor --project .
```

Doctor should end with `Ready.` Fix the first failed row before continuing.

### 4A. Run your first test {#_4a-check-and-run-one-named-test}

```bash
glade check --project .
glade test --project . --class CaseServiceTest --method savesCaseStatus --no-progress
```

A clean check exits `0`. Look for `1 selected, 1 passed, 0 failed`.
With `--json`, summary fields `total` and `passed` are `1`. A run with
zero tests gives you no evidence about this assertion. [Troubleshoot an empty run](/help/troubleshooting#a-test-command-exits-zero-but-runs-no-tests).

### 5A. Break an assertion {#edit}

In `CaseServiceTest.cls`, change `New` to `Closed` on line 7 and rerun the test.

<LocalTrace view="quickstart" />

The failed assertion exits `100`. [See the JSON and JUnit reports](/guide/workflows/ci#case-reports).

### 6A. Fix it and rerun

Restore line 7 to `Assert.areEqual('New', ticket.Status);` and rerun the same command.

```bash
glade test --project . --class CaseServiceTest --method savesCaseStatus --no-progress
```

Expected: `1 selected, 1 passed, 0 failed`. `glade test failed` reruns only the last failures.

### 7A. Open the test in VS Code

```bash
glade editor install vscode --force
code .
```

Open `CaseServiceTest.cls` and select the CodeLens
`Run Local Test CaseServiceTest.savesCaseStatus`.
See [Use Glade in VS Code](/guide/editor#_2-run-one-local-test) for editor setup.

### 8A. Stop at a breakpoint

In `CaseService.cls`, set a breakpoint beside line 4, `insert ticket;`.
In `CaseServiceTest.cls`, select `Debug Local Test CaseServiceTest.savesCaseStatus`.
[Inspect the case before the insert](/guide/workflows/debug-apex).

### 9A. Run it in CI

Commit the sample as its own repository, then follow
[Run the sample in CI](/guide/ci-artifacts#run-the-sample-in-ci).

## Route B: Use my Salesforce DX project {#existing-project}

New to Glade? [Install and verify Glade](#install-for-project) before setting up your project.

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
as the process exit code. [Troubleshoot an empty run](/help/troubleshooting#a-test-command-exits-zero-but-runs-no-tests).

From a passing run, you can [try the edit-and-rerun steps](#edit) with your own
test, [debug in VS Code](/guide/workflows/debug-apex), or [set up CI](/guide/workflows/ci).
Use [Run Apex tests](/guide/workflows/apex-tests) to choose the next scope. To
run the whole suite:

```bash
glade test --project .
```

## API versions are separate contracts

| Version axis | Current local contract |
| --- | --- |
| Apex source | 50.0-68.0 |
| Historical Apex source below 50.0 | Unsupported; a well-formed version is preserved by the loader and runs at 50.0 with an advisory |
| HTTP Execute Anonymous admission | Tooling GET 38.0–68.0, Tooling POST 65.0–68.0, native Apex SOAP 38.0–68.0 (legacy SOAP has its own rules) |
| CLI `glade exec` | Preserves the project source version without applying the HTTP gate |
| LWC bundles | 50.0-68.0; bundles below 58.0 are compiled with 58.0 semantics, and unversioned bundles default to 68.0 |
| Visualforce | 50.0-68.0 |
| Local HTTP endpoints | 60.0, 65.0, 66.0, 67.0, 68.0; default 65.0 |

The supported window is Salesforce API 50.0-68.0 for Apex, LWC and Visualforce.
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
`rm -r case-status` from the directory that holds it. For a kept project,
clear only Glade's project-local test startup cache after a branch switch or
stale result:

```bash
glade test clear-cache --project .
```

- [Run Apex tests](/guide/workflows/apex-tests)
- [Debug Apex](/guide/workflows/debug-apex)
- [Explore bundled examples in the browser workbench](/guide/examples)
- [Execute Apex and SOQL](/guide/playground)
- [Report a reproducible issue](https://github.com/glade-sh/glade/issues)

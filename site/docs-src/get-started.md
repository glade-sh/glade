---
title: Get started with Glade
titleTemplate: false
pageType: tutorial
canonicalTask: /get-started
description: Install Glade and run one of your own Apex tests in three steps.
---

# Get started

Run one of your own Apex tests in three steps. You need macOS, Linux or Windows. On macOS and Linux you also need `curl` and Python 3. On a Mac, <code style="white-space: nowrap">xcode-select --install</code> adds Python 3.

## 1. Install {#install}

```bash
curl -fsSL https://glade.sh/install.sh | sh
export PATH="$HOME/.local/bin:$PATH"
```

On Windows, run this in PowerShell instead, then open a new terminal. Not every release has Windows archives; if the latest one has none, the installer says so and changes nothing.

```powershell
irm https://glade.sh/install.ps1 | iex
```

Add the second line to your shell profile to keep it. If the installer stops, see [installer troubleshooting](/help/#the-installer-stops).

## 2. Open your project {#open-your-project}

<span id="existing-project"></span>

```bash
cd my-salesforce-project
```

This is the folder with `sfdx-project.json` in it. `my-salesforce-project` and, below, `MyTest` are examples: use your own names. No project? Use the [sample](#no-project-handy).

## 3. Run a test class {#run-a-test-class}

```bash
glade test --class MyTest
```

Pick a class that already passes in your org. You should see `1 passed` or more.

## After your first test {#result}

**It passed.** Next: run everything with `glade test`, [try anonymous Apex](/guide/playground), [preview a component](/guide/workflows/lwc-preview), or [debug in VS Code](/guide/editor).

**It failed, but passes in your org.** Check [What works](/what-works). If it is not listed there, [report it](https://github.com/glade-sh/glade/issues).

**It says `missing test class`.** Check the class name.

**It says `no Salesforce project found`.** Open the folder that has `sfdx-project.json` in it.

## No project handy? {#no-project-handy}

<span id="sample-project"></span>

Download the [sample](/case-status.zip), unzip it, open the `case-status` folder and run `glade test`.

```bash
curl -fsSLO https://glade.sh/case-status.zip
unzip case-status.zip
cd case-status
glade test
```

You should see `1 selected, 1 passed, 0 failed`.

On Windows, unpack the sample with `Expand-Archive case-status.zip` in PowerShell.

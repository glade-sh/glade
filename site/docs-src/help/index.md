---
pageType: recovery
canonicalTask: /help/
title: Glade help
titleTemplate: false
description: Fix a missing command, an empty test run or a result that differs from Salesforce.
---

# Help

## `glade: command not found` {#command-not-found}

Run `export PATH="$HOME/.local/bin:$PATH"`, and add that line to your shell profile. If it still fails, check that `~/.local/bin/glade` exists (or your `GLADE_INSTALL_DIR`); if not, run the [installer](/get-started#install) again.

## `no Salesforce project found` {#no-project}

Open your project folder. `sfdx-project.json` must be in it or above it, or pass `--project <path>`.

## 0 selected, or no tests run {#a-test-is-not-discovered}

A run can exit `0` with no tests. For `glade test changed`, nothing changed that reaches a test: run the class by name or the whole suite. Otherwise check that the test class is in a package directory listed in `sfdx-project.json` and that its methods are tests.

## `missing test class` {#missing-test-class}

Check the class name. `--class` and `--method` take exact names; a wrong method says `missing test method`.

## `Visualforce digest cache is off ... group-writable` {#digest-cache}

It is harmless, but starts are slower. Run `chmod g-w .` in the project folder. Many Linux systems create folders this way.

## A test cannot see or save a custom field {#custom-field-access}

No profile or assigned permission set grants the field. See [custom fields need a grant](/guide/workflows/apex-tests#field-grants).

## Passes in Glade, fails in Salesforce, or the reverse {#differs}

Check [What works](/what-works) and [Known limits](/guide/known-limitations). Tests here run as a local user in `America/Los_Angeles` with broad object permissions when the project has no profiles; custom fields still need a grant. See [running user](/guide/modules#running-user). Then report it with the smallest example that shows it.

## A breakpoint never stops {#a-breakpoint-is-not-hit}

Run the test without the debugger first, then follow [the breakpoint checks](/guide/editor#a-breakpoint-is-not-hit).

## Something else {#doctor}

Run `glade doctor` and read the first line that fails, with its `Fix:` section.

| Line | Fix |
| --- | --- |
| Project | Run it in the folder with `sfdx-project.json` or `glade.yml`, or pass `--project`. |
| Config | Run the printed `glade init` or `glade config validate` command. `glade test` does not need `glade.yml`; `doctor` reports it as missing. Check the file that `init` creates before you commit it. |
| Parser | Reinstall a release, or rebuild with `CGO_ENABLED=1` and a C compiler. |
| Local data | Tests still run. Run `glade db inspect` before you use the database. |
| LWC tools | Tests still run. Previews need them: reinstall the release. |

`Ready.` means the project can be checked and tested. It does not mean a test ran or that Salesforce was contacted. An error code such as `GLADESEMA002` is explained by `glade explain <code>` and in the [error reference](/reference/errors#common-codes).

## The installer stops {#the-installer-stops}

- **Missing `curl`, `mkfifo` or a checksum tool:** install it. Either `shasum` or `sha256sum` will do.
- **Python 3 missing or broken:** put a working `python3` on your path. On a Mac, `xcode-select --install`.
- **It asks for `gh`:** `GLADE_REQUIRE_PROVENANCE=1` needs a current GitHub CLI. Without that setting, an install without `gh` checks only the SHA-256.
- **Could not fetch public attestations:** GitHub may be rate limiting. Run `gh auth login` and retry. A failed signature check stops the install.
- **Checksum missing or wrong:** if it repeats, [download by hand](/guide/installation#manual-download).
- **Download timed out:** the installer falls back to GitHub Releases and reports the curl exit code. Check your network or proxy.

## Other problems {#other}

| Symptom | Do this |
| --- | --- |
| VS Code cannot find `glade` | Run `glade editor doctor vscode` where `glade version` works; restart VS Code after changing `PATH`. |
| The `sf` CLI cannot find your local org | [Start and authorize it again](/guide/glade-orgs#register), in the same terminal and `sf` config. |
| CI loses reports, or a plugin is not restored | [CI failures](/guide/workflows/ci#diagnose-a-failed-run) and [plugin lock files](/guide/workflows/ci#plugin-lock-files). |
| Time values differ after inserting users | Set `TimeZoneSidKey`, or use the GMT methods. |
| A test server refuses to connect after an upgrade | Stop it with the old binary or Ctrl-C and start it again: [upgrading a test server](/guide/modules#upgrading-a-test-server). |

## Report a bug {#report}

[Report it on GitHub](https://github.com/glade-sh/glade/issues/new/choose). Leave out private code, credentials and customer data. Report vulnerabilities [privately](/guide/security-trust#report-a-vulnerability), not in an issue.

```text
glade version:
OS and CPU:
Command (copied from your terminal):
Exit code (echo $? right after it):
Error code, if one printed:
Expected:
Actual (first 20 lines of output):
First failed line of glade doctor:
Smallest public example (class, test, data):
```

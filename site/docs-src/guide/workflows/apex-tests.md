---
description: Run every Apex test, one class or method, only what changed, or the last failures, and watch for edits.
pageType: guide
canonicalTask: /guide/workflows/apex-tests
---

# Run tests

Run these in your project folder or below it. [Get started](/get-started) covers the install.

| To run | Use |
| --- | --- |
| Every test | `glade test` |
| One class | `glade test --class MyTest` |
| One method | `glade test --class MyTest --method savesCase` |
| Tests your uncommitted edits affect | `glade test changed` |
| Tests your branch affects | `glade test changed --since origin/main` |
| Tests that failed last time | `glade test failed` |
| Tests again on every save | `glade dev watch` |

To check your code without running tests, use `glade check`.

## Read the result {#results}

In the [sample](/get-started#no-project-handy), `glade test` prints:

```text
Glade test

1 selected, 1 passed, 0 failed

Selected: 1
Passed:   1
Failed:   0
Runtime:  7s

  ✓  CaseServiceTest.savesCaseStatus  295ms

Next:
  glade dev watch
```

With the expected status in `CaseServiceTest.cls` changed from `New` to `Closed`, it exits `100` (file path shortened):

```text
1 selected, 0 passed, 1 failed

  ✗  CaseServiceTest.savesCaseStatus  14ms

  CaseServiceTest.savesCaseStatus
  System.AssertException: Assertion Failed: Expected: Closed, Actual: New

  Class.CaseServiceTest.savesCaseStatus: line 7, column 1

  .../case-status/force-app/main/default/classes/CaseServiceTest.cls:7
```

- A failed assertion or uncaught Apex exception exits `100`.
- A compile error or an unsupported Salesforce feature counts as an error and exits `1`.
- A run that selects no test exits `0`. It proves nothing: read the counts.
- A JSON `status` of `partial` means a test was skipped and none failed. Check the skipped tests.

`--json` writes [one JSON document](/reference/output). `--junit reports/glade-junit.xml` writes a JUnit file.

### Compile errors {#compile-errors}

A compile error blocks only the classes and triggers it reaches. Their tests report `compile_error`, the rest run, and the run exits `1`. [Which classes are excluded](/reference/output#test-exclusions).

## Custom fields need a grant {#field-grants}

`glade test` treats custom fields as a newly deployed org does. A field that no profile or assigned permission set grants is not accessible, createable or updateable, also for the System Administrator. Required and master-detail fields need no grant.

If your org gives that access through a permission set, name it in `glade.yml`:

```yaml
test:
  permissionSets: [Your_Admin_Permission_Set]
```

Use `permissionSetGroups` for a permission set group. This setting applies to `glade test` only. For `glade exec` and the local server, grant the field in the profile, for example `profiles/Admin.profile-meta.xml`. See [test user permissions](https://github.com/glade-sh/glade/blob/main/docs/CONFIG.md#test-user-permissions).

## One class or method {#one-test}

```bash
glade test --class CaseServiceTest
glade test --class CaseServiceTest --method savesCaseStatus
glade test --filter CaseService
```

`--class` and `--method` take exact names, and `--method` needs `--class`. `--filter` runs matching classes or methods. An unknown class fails with `missing test class` and an unknown method with `missing test method`. A `--filter` that matches nothing selects no test. In VS Code, [run a test from the line above it](/guide/editor#run-tests).

## Changed tests {#changed-tests}

```bash
glade test changed
glade test changed --since origin/main
```

`changed` compares your working tree, including staged and untracked files that git does not ignore, with a git ref. The default ref is `HEAD`. Fetch it first. Glade compares with that ref directly, not the merge base.

- A changed class selects the tests that reach it, directly or through other classes (transitively). A changed test class selects itself.
- Metadata and unknown file types select more, up to the whole suite.
- When Glade cannot prove a smaller set is safe, it runs everything.

With nothing changed, it selects nothing and still exits `0`:

```text
0 selected, 0 passed, 0 failed
```

That proves nothing. `glade test changed` does not accept `--junit`; use `glade test --changed-since origin/main --junit <file>` for that.

## Failed tests {#failed-tests}

`glade test failed` (or `glade test --last-failed`) reruns what failed in the last completed run. It reads `.glade/`, so a fresh checkout prints `No failed tests recorded.` After the fix, run your original selection again.

## Run on every save {#watch-mode}

```bash
glade dev watch
```

It runs all tests, then the affected tests on each save. Press Ctrl-C to stop. Only then are the run files saved, and the last line says where.

```text
Running all tests once, then waiting for changes.

Glade test

1 selected, 1 passed, 0 failed

...

Waiting for changes. Press Ctrl-C to stop.

Stopped. Run files are in .glade/runs/20261222-073934.
```

Editors and scripts can use `glade test --watch`, which prints [one JSON event per line](/reference/output#watch-events).

## Large suites {#split-suites}

```bash
glade test --class-file test-classes.txt
glade test --shard-count 4 --shard-index 0
glade test --shard-count 4 --duration-history .glade/test-durations.json --write-class-shards reports/test-shards
glade test --parallelism 8
```

A class file lists one exact class per line. `--parallelism` sets the total worker count; add `--no-parallel-methods` for tests that share local state. [How shard files and durations work](/guide/modules#large-suites).

Time and governor limits, the running user, caches and profiling are in [How Glade works](/guide/modules#how-tests-run).

## Passing here is not passing in Salesforce {#salesforce}

Live callouts, delivered email, exact governor accounting and hosted services still need your org. See [What works](/what-works) and [Known limits](/guide/known-limitations), and run your final tests in an org before you release.

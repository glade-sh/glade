---
description: Exit codes, JSON and NDJSON output, watch events and doctor fields, for scripts and CI.
pageType: reference
canonicalTask: /reference/output
---

# Output and exit codes

For scripts and tools. People read the default text output, which may change between releases: do not parse it in CI. Use `--json` or a report format.

## Exit codes {#exit-codes}

| Code | Meaning |
| ---: | --- |
| 0 | Success |
| 1 | Command failure, including compile diagnostics, runtime or internal errors, and stopped test runs |
| 2 | Invalid command, arguments, flags or output mode |
| 3 | Missing Glade configuration, reported by config commands |
| 100 | Apex test failure, including a selected test invalidated by a dependency signature |

`glade test` and `glade check` exit `1` with `no Salesforce project found` in a folder that has no Apex files and no `sfdx-project.json` or `glade.yml` in it or above it. A folder of loose Apex still works.

Other compile-only test runs and unsupported test runs return `1`. An empty test selection can return `0`, so check the counts and per-test outcomes. Plugins can report their own codes.

Codes `4` (unsupported runtime boundary), `5` (external dependency), `70` (internal error) and `130` (interrupted) are reserved, but commands do not use them consistently. Do not classify a failure by them; read the diagnostics.

In Bash or Zsh, set `pipefail` so that `| jq` does not hide a failed Glade command:

```bash
set -o pipefail
glade check --json --no-progress | jq .
```

## Which command writes what {#output-modes}

| Command | Default output | Machine output | To a file |
| --- | --- | --- | --- |
| `glade doctor` | Summary ending in `Ready.` | `--json` | none |
| `glade check` | Text | `--json`, `--format sarif`, `--format github` | `--output <path>` |
| `glade test` | Text | `--json` | `--junit <path>` (output stays text) |
| `glade test --watch` | NDJSON events | none needed | none |
| `glade exec` | Result and `USER_DEBUG` lines | `--json` | none |
| `glade parse` | One `path: kind Name` line per file | `--json` | none |
| `glade report assess`, `cruft`, `refactor-proof` | JSON, or `report: <path>` with `--out` | `--format json`, `html` or `md` | `--out <path>` |
| `glade debug profile` | Text | `--json`, `--format markdown` | none |
| `glade profile analyze` | Text | `--json`, `--format markdown` or `pprof` | none |

`glade report` also exports GitHub annotations and zip files. `glade check --format github` prints nothing when there are no diagnostics. A wrong `--format` value is a usage error, for example `glade report assess --format markdown` exits `2`.

## Machine output {#machine-output}

```bash
glade doctor --json
glade check --json
glade test --json --no-progress
glade exec --json "System.debug('local');"
glade debug profile --log apex.log --json
```

With `--json`, a built-in command writes exactly one JSON document to stdout, even when it fails. Progress and human messages go to stderr. Commands with their own JSON shape keep it; text-only results, such as help and wizards, come in an envelope with the text in `data.output`. `--json` as the value of another flag, or after `--`, is an ordinary value such as a file name. A command exits `2` when stdout is one of its own files, such as the `--db` database or an artifact path; if that file already has content, the message goes only to stderr and the file is left alone.

Watch, DAP, LSP and server commands stream their own protocols and return a usage error for `--json`. Watch modes write NDJSON.

`glade test failed --json` with no saved failures writes a JSON result with status `empty`, exit code `0`, and zero tests.

### Progress, color and paths {#progress}

`--no-progress` silences progress in logs and CI (`--quiet` where a command has it). `--progress-json` writes NDJSON progress to stderr. Color is off when output is not a terminal, or with `NO_COLOR` or `TERM=dumb`; `--color` and `--no-color` are reserved and not wired into every command. Text output uses project-relative paths; verbose output may show absolute ones.

### Watch events {#watch-events}

`glade test --watch` prints one JSON event per line (NDJSON): file changes, the tests selected, each run's start and result. One edit to `CaseService.cls` in the sample prints:

```json
{"schemaVersion":1,"event":"watch.tests_selected","time":"2026-12-22T03:11:18.171830124Z","selection":{"mode":"direct","testClasses":["CaseServiceTest"],"reason":"changed types reach affected tests"}}
```

`mode` is `direct` (a precise set), `all` (the safe fallback) or `none` (nothing to run). Body-only Apex edits update in place; metadata, configuration or layout changes rebuild the project.

`glade test --watch-once` runs the suite, or your `--class` and `--method`, then exits. It does not wait for a change or look at git. Add `--daemon` to keep the index warm in the watch process. `glade test --wizard` prints the suggested loop commands without running tests.

## JSON envelope {#envelope}

Priority commands write a versioned envelope. Some commands still use their own shape, and command-specific data may appear under `data`. Fields after `exitCode` depend on the command and may be left out. No JSON Schema files are published; these tables are the contract.

`glade test --json --no-progress` on the sample, without the `data` block, with paths shortened:

```json
{
  "schemaVersion": "1.0",
  "command": "test",
  "status": "passed",
  "exitCode": 0,
  "summary": {
    "total": 1, "passed": 1, "failed": 0, "skipped": 0,
    "compileErrors": 0, "runtimeErrors": 0, "unsupported": 0,
    "errors": 0, "durationMs": 3366
  },
  "suggestions": ["glade dev watch"],
  "tests": [
    {
      "className": "CaseServiceTest",
      "durationMs": 47,
      "methodName": "savesCaseStatus",
      "name": "CaseServiceTest.savesCaseStatus",
      "selectedSourceFile": ".../classes/CaseServiceTest.cls",
      "sourceFile": ".../classes/CaseServiceTest.cls",
      "status": "pass"
    }
  ]
}
```

For `glade test`, `empty` means a successful summary with zero tests and exits 0. A terminal stop reason overrides the status to `stopped` and exits 1. Neither shows that a complete run happened. Failures and exclusions take precedence over `empty`. `partial` means a test was skipped and none failed.

### Fields {#fields}

| Field | Type | Notes |
| --- | --- | --- |
| `schemaVersion` | string | Envelope version. Current value is `1.0`. |
| `command` | string | Command that produced the output. |
| `status` | string | Command-dependent: `passed`, `failed`, `partial`, `unsupported`, `empty`, or `stopped` where supported. Handle unknown future values conservatively. |
| `exitCode` | number | Process exit status. |
| `project` | object | Project root and package information when known. |
| `summary` | object | Command-specific counts. |
| `diagnostics` | array | Stable diagnostic objects. |
| `artifacts` | array | Files written by the command. |
| `timings` | object | Timings when reported. |
| `suggestions` | array | Next commands to run. |
| `tests` | array | Flat test rows for `glade test`. |
| `data` | object | Command-specific detail during migration. |
| `excludedClasses` | array | Invalid classes, their dependents, and excluded triggers for `glade test`. |

### Test exclusions {#test-exclusions}

A compile error blocks only what it reaches. The class with the error is excluded, with every class and trigger that refers to it, directly or through others. Their tests report `compile_error`. All other tests run, and the run exits `1` while anything is excluded, even if every test that ran passed. A variable, parameter, field, method or inner class that happens to share a class's name is not a reference, and neither is a `Type.forName` string. Console, JUnit, GitHub annotation and HTML reports, and the JSON `excludedClasses` list, name each excluded class and the class with the error.

A missing package dependency excludes what refers to its namespace. A syntax error, an error that cannot be traced to a class, or bad class metadata (such as an unsupported `apiVersion`) blocks the whole project: every test reports `compile_error`, and the first one lists the diagnostics.

`summary.excludedClasses` counts exclusions, including non-test classes and
triggers. Each `excludedClasses` entry has `className`, `file`, `line`,
`dependsOn`, `root`, and `message`. A root with multiple errors may include
`problems`, an array of line/message pairs. Excluded tests appear as
`compile_error` test rows. Any exclusion makes the command exit `1`.
When a compile error keeps the whole project from running, every selected test
is a `compile_error` row. Only the first row's `problem.message` lists every
diagnostic, each once; later rows keep the first diagnostic line and name the
row that carries the full list.

## Doctor JSON

`glade doctor --json` has its own schema version `1.1`, with fields such as
`parserOK`, `parserStatus` and toolchain and project status. It does not use the
envelope above. Inspect a command's own shape before you parse it.

In v0.3.0, `glade doctor --json` uses a flattened `1.1` object because its
fields predate the shared envelope. Version `1.1` limits readiness to Apex and
treats LWC toolchain and local data health as separate advisories. Older v0.2.15
binaries write schema `1.0`, so select fields by the installed schema version.
Important fields are:

| Field | Type | Notes |
| --- | --- | --- |
| `readinessScope` | string | `apex`; `status` and `exitCode` describe Apex check/test prerequisites. |
| `apexReady` | boolean | Whether the project, configuration, and parser are ready for Apex check/test. |
| `projectOK` | boolean | The resolved local project could be loaded. |
| `projectRoot` | string | Resolved absolute project root when known. |
| `configOK` / `configMissing` | boolean | Distinguish an invalid config from an absent one. |
| `configStatus` | string | Parse or validation detail for an invalid config. |
| `sourceApiVersion` | string | Project Apex API default; individual class metadata can override it. |
| `sourceApiInCheckedWindow` | boolean | The default is in the 50.0 through 68.0 checked window. This does not mean Salesforce was queried during this run. |
| `parserOK` | boolean | The binary passed a real Apex parser self-check. |
| `toolchainOK` | boolean | LWC compiler/runtime assets were found. This is advisory for Apex check and test. |
| `localData` | object | Project-local DB state and schema binding when present; a failed state is advisory for Apex and blocks DB-backed confidence. |
| `salesforceBoundary` | string | States that doctor did not contact Salesforce. |
| `suggestions` | array | Project-scoped next commands after a ready result. |
| `recovery` | array | Project-scoped recovery steps after a failed result. |
| `advisories` | array | Non-blocking historical-version or LWC-toolchain guidance. |

For recognized `doctor` flags, setup failures such as a missing project path or
malformed `glade.yml` still emit the doctor JSON object with `status: "failed"`
and the matching nonzero `exitCode`.

When source uses undeclared org features or project permission-set assignments,
the optional `orgSetup` array contains setup advice. It is omitted when there
are no suggestions. Each entry has:

| Field | Meaning |
| --- | --- |
| `kind` | `feature` or `permissionSet`. |
| `feature` | Feature name for a feature suggestion; otherwise omitted. |
| `names` | Permission-set API names for a permission-set suggestion; otherwise omitted. |
| `reason` | Source evidence that prompted the suggestion. |
| `files` | Up to three project-relative files containing evidence; omitted when empty. |
| `yaml` | Suggested `glade.yml` block, retaining existing configured entries. |

Suggestions do not enable features or assign permissions, and do not change
doctor's `status` or `exitCode`. See [setup suggestions](/reference/config#setup-suggestions).

## Diagnostics {#diagnostics}

Each diagnostic has `severity` and `message`. `code` and `docs` appear when the
diagnostic has a code. `file` is project-relative. `line`, `column`, and
`range` appear when the diagnostic has a position; `range` holds `start` and
`end`, each with `line`, `column`, and `offset`. `why` and `try` are present
only for `GLADESEMA002` and `GLADESCHEMA001`. The `docs` link ends in the
lowercase code and redirects to the [error codes](/reference/errors) page.
The page documents only some codes; a link for another code, such as
`GLADESEMA013`, lands on the page without a matching section.

From a copy of the sample with one variable misspelled, `glade check --json` exits `1` and reports (first entry):

```json
{
  "code": "GLADESEMA013",
  "severity": "error",
  "message": "Variable does not exist: tickt",
  "file": "force-app/main/default/classes/CaseService.cls",
  "line": 4,
  "column": 12,
  "range": {
    "start": { "line": 4, "column": 12, "offset": 172 },
    "end": { "line": 4, "column": 17, "offset": 177 }
  },
  "docs": "https://glade.sh/guide/errors#gladesema013"
}
```

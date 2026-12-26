# CLI output contract

This document is the shared contract for Glade command output. For the user guide, see [CLI output modes](https://glade.sh/reference/output) on the site.

## Output modes

- Default output is concise human text, except for documented machine-output commands such as `debug parse`. It leads with the user outcome.
- `glade exec --debug` and `glade test --debug` open a DAP snapshot session.
- With `--json`, built-in commands write one JSON document to stdout on success or failure.
- `--format` selects output such as SARIF, GitHub annotations, Markdown, or HTML where supported. Use `glade test --junit <path>` for JUnit XML.
- `--quiet` suppresses nonessential human progress.
- `--plain` is reserved for future grep-friendly output.
- `--no-progress` suppresses progress output.
- `--color auto|always|never` is the target color contract. Current commands honor `NO_COLOR`, `TERM=dumb`, and non-TTY output. `--no-color` is reserved as an alias for `--color never`.

## Exit codes

Built-in commands use the following exit codes.

```text
0    success
1    command failure, including compile diagnostics, internal errors, and stopped test runs
2    invalid command-line arguments, flags, or output modes
3    missing Glade configuration reported by config commands
100  Apex test failure, including a selected test invalidated by a dependency signature
```

`glade test`, `glade check` and `glade dev watch` return `1` in a folder that has
no `sfdx-project.json` or `glade.yml`, here or above, and no Apex files. With
`--json`, the result is one JSON document.

Scripts should use the process exit code and inspect command diagnostics.
Installed plugins can return their own statuses. See the
[exit-code reference](../site/docs-src/guide/exit-codes.md).

## Stdout and stderr

Stdout carries the primary command result. Stderr carries progress, warnings,
human diagnostics, prompts, and internal messages.

With `--json`, stdout contains one JSON document even when setup fails.
Each command reads `--json` (or `-j`) with its own flags. The same text in a flag value position or after `--` is an ordinary value, such as a file name or an org alias.
A command refuses with exit code `2` when stdout is one of its own files, such as the `--db` database (any SQLite DSN form) or an artifact path. If stdout is open over that file's existing contents, the refusal goes only to stderr and the file is left unchanged.
Commands with existing machine payloads keep their format. Text-only results
such as help and wizards appear in the envelope's `data.output` field.
`glade test failed --json` with no saved failures writes a JSON result with status `empty`, exit code `0`, and zero tests.

Watch uses NDJSON on stdout. Watch, DAP, LSP, and live servers return a
structured usage error if invoked with `--json`. Explicit
`--progress-json` events use stderr. Raw anonymous Apex debug logs requested
alongside `--json` also go to stderr.

`glade debug parse --log <path>` writes the parsed-log payload on success.
With `--json`, failures use the standard error envelope.

## JSON envelope

This excerpt shows the required fields on a successful `glade check --json` result.

```json
{
  "schemaVersion": "1.0",
  "command": "check",
  "status": "passed",
  "exitCode": 0
}
```

Additional fields such as `project`, `summary`, `diagnostics`, `artifacts`,
`timings`, and `suggestions` are command-dependent. Existing
package-level JSON structs remain available inside the `data` field where needed
during migration; some commands still return their own JSON shape. Consumers
must use the schema for the specific command and mode.

## Test exclusions and automation diagnostics

`glade test --json` includes an `excludedClasses` array for invalid classes,
their dependents, and excluded triggers. Entries carry `className`, `file`,
`line`, `dependsOn`, `root`, and `message`; roots with multiple errors may also
carry `problems`. `summary.excludedClasses` is the count. Exclusions make the command fail
even when every executed test passes. A selected test invalidated by a
dependency signature returns exit code `100` and retains its compile
diagnostic. Other compile-only failures return exit code `1`.

`glade test --json` includes a `notRun` array for the files that Glade itself
cannot run, whole or in part, although Salesforce runs them: flows and workflow
rules with unsupported elements, files that cannot be loaded, and class or
trigger bodies that the interpreter does not support. It also names the triggers
and record-triggered flows of a package that is loaded from an artifact, which
has no bodies. Entries carry `kind`
(`class`, `trigger`, `flow`, `workflow` or `metadata`), `name`, `file`, and
`problems` with `message` and, where known, `code` and `line`.
`summary.notRun` is the count. These files do not fail the command. The console
report writes one line for each file; the GitHub annotations are warnings. The
`watch.run_finished` event of `glade test --watch` carries `excludedClasses` and
`notRun` in its `summary`.

`glade check` includes automation diagnostics: `GLADEAUTO001` for unsupported
workflow behavior, `GLADEAUTO002` for unsupported Flow behavior, `GLADEAUTO003`
for skipped unreadable or malformed automation files, and `GLADEAUTO004` for
invalid supported Flow definitions. The first three are warnings; the last is
an error. A skipped file does not disable other automation files.

`glade doctor --json` uses its own schema, currently `1.1`, including
`parserOK`; do not infer its shape from the priority-command envelope.
Its optional `orgSetup` array contains undeclared feature or permission-set
advice with `kind`, `feature` or `names`, `reason`, evidence `files`, and suggested
`yaml`. It is omitted when empty. This advice does not change runtime setup or
the command's exit code. See [configuration suggestions](CONFIG.md#undeclared-setup-suggestions).

## Diagnostics

Human diagnostics use:

```text
force-app/main/default/classes/Broken.cls:2:3
error GLADESEMA002 Invalid type: MissingType
```

Default human output uses project-relative paths. Absolute paths are for verbose/debug output.

## Prompting

Interactive commands should make prompting explicit:

- `--wizard` prints a recommended command without making changes.
- `--yes` accepts inferred defaults.
- `--no-input` should fail instead of prompting where prompting is implemented.

Human output may evolve for clarity. JSON envelope fields are versioned and should remain stable.

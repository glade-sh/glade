# CLI output contract

This document is the shared contract for Glade command output. For the user guide, see [CLI output modes](https://glade.sh/guide/cli-output) on the site.

## Output modes

- Default output is concise human text, except for documented machine-output commands such as `debug parse`. It leads with the user outcome.
- `--verbose` and `--debug` may show internal detail and absolute paths.
- Completed result-producing `--json` modes write JSON to stdout; see the legacy and watch exceptions below.
- `--format` writes specialized artifacts such as SARIF, GitHub annotations, JUnit, Markdown, or HTML where a command supports them.
- `--quiet` suppresses nonessential human progress.
- `--plain` is reserved for future grep-friendly output.
- `--no-progress` suppresses progress output.
- `--color auto|always|never` is the target color contract. Current commands honor `NO_COLOR`, `TERM=dumb`, and non-TTY output. `--no-color` is reserved as an alias for `--color never`.

## Exit codes

Current built-in commands use these results:

```text
0    success
1    command failure, including diagnostics, test failures, and most usage errors
2    unknown top-level command
3    config discovery failure where explicitly reported by config commands
```

The broader taxonomy in `glade help exit-codes` reserves `4` for
unsupported runtime boundaries, `5` for external dependencies, `70` for internal
errors, and `130` for interruption. These are not consistent current mappings.
Scripts should treat any nonzero exit as failure and inspect the command's
diagnostics. See the [exit-code reference](../site/docs-src/guide/exit-codes.md).

## Stdout and stderr

Stdout carries primary command output, JSON, and machine-readable formats.

Stderr carries progress, warnings, non-primary status messages, and debug/internal messages.

Result-producing JSON modes keep progress off stdout.
An error before result construction may leave stdout empty and report the error
only on stderr. Check the process exit code before parsing output. Watch modes
emit NDJSON events rather than a single result envelope. Wizard output and
legacy paths such as `glade test failed --json` with no saved failures still
print human text.

`glade debug parse --log <path>` writes parsed-log JSON on success, without
the priority-command envelope. Its accepted `--json` flag is a compatibility
no-op; early failures may write only to stderr.

## JSON envelope

Priority command JSON uses this envelope at the CLI boundary:

```json
{
  "schemaVersion": "1.0",
  "command": "check",
  "status": "passed",
  "exitCode": 0,
  "project": {},
  "summary": {},
  "diagnostics": [],
  "artifacts": [],
  "timings": {},
  "suggestions": []
}
```

Fields after `exitCode` are command-dependent and may be omitted. Existing
package-level JSON structs remain available inside the `data` field where needed
during migration; some commands still return their own JSON shape. Consumers
must use the schema for the specific command and mode.

## Test exclusions and automation diagnostics

`glade test --json` includes an `excludedClasses` array for invalid classes,
their dependents, and excluded triggers. Entries carry `className`, `file`,
`line`, `dependsOn`, `root`, and `message`; roots with multiple errors may also
carry `problems`. `summary.excludedClasses` is the count. Any exclusion makes
the command exit `1`, even when every executed test passes.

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
force-app/main/default/classes/RefinementService.cls:12:18
error GLADESEMA002 unknown type RefinementService
```

Default human output uses project-relative paths. Absolute paths are for verbose/debug output.

## Prompting

Interactive commands should make prompting explicit:

- `--wizard` prints a recommended command without making changes.
- `--yes` accepts inferred defaults.
- `--no-input` should fail instead of prompting where prompting is implemented.

Human output may evolve for clarity. JSON envelope fields are versioned and should remain stable.

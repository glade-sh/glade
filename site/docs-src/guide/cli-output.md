---
pageType: reference
canonicalTask: /guide/automation
---

# CLI output modes

Glade writes human output first. It names the result, the file or artifact that changed, and the next command to run. This is `glade check` on the [Quickstart sample](/guide/quickstart#sample-project):

```text
Glade check

✓ No diagnostics found

Checked:
  Apex types   3
  Triggers     0
  Objects      26
```

## Which command writes what

| Command | Default stdout | Machine output | Written to a file |
| --- | --- | --- | --- |
| `glade doctor` | Readiness summary ending in `Ready.` | `--json` | none |
| `glade check` | Text summary | `--json`, `--format sarif`, `--format github` | `--output <path>` |
| `glade test` | Text summary | `--json` | `--junit <path>` (stdout stays text) |
| `glade test --watch` | NDJSON events, one per line | none needed | none |
| `glade exec` | `✓ Anonymous Apex executed` and `USER_DEBUG` lines | `--json` | none |
| `glade parse` | One `path: kind Name` line per file | `--json` | none |
| `glade report assess`, `cruft`, `refactor-proof` | JSON envelope, or `report: <path>` with `--out` | `--format json`, `--format html`, `--format md` | `--out <path>` |
| `glade debug profile` | Text | `--json`, `--format markdown` | none |
| `glade profile analyze` | Text | `--json`, `--format markdown`, `--format pprof` | none |

`glade check --format github` prints nothing when there are no diagnostics. A
bad `--format` value is a usage error: `glade report assess --format markdown`
exits 1 with `--format must be json, html, or md` on stderr.

## Human output

Default command output is for a terminal. It uses short sections, project-relative paths, and `Next:` or `Try:` commands after non-trivial results.

Human output may change when it makes the command clearer. Do not parse it in CI.

## Machine output

Use `--json` when a script needs stable fields.

```bash
glade doctor --project . --json
glade check --project . --json
glade test --project . --json --no-progress
glade exec --json "System.debug('local');"
glade debug profile --log apex.log --json
```

Completed result-producing JSON modes write JSON to stdout and progress to
stderr. For `glade doctor --json`, recognized flags also keep missing-project
and malformed-config setup failures in JSON. Flag syntax errors are CLI usage
errors and remain human diagnostics on stderr. Watch modes emit NDJSON events.
Wizard output and legacy paths such as `glade test failed --json` with no saved
failures still print human text; do not parse those as a result envelope.

## Progress

Use `--no-progress` for logs, CI, and copied examples.

```bash
glade check --project . --no-progress
glade test --project . --json --no-progress
```

`--progress-json` writes NDJSON progress events to stderr for tools that want a live feed.

## Color

Glade disables color for non-TTY output, `NO_COLOR`, and `TERM=dumb`.

```bash
NO_COLOR=1 glade check --project .
TERM=dumb glade test --project .
```

The target contract reserves `--color auto|always|never` and `--no-color`. Until those flags are wired through every command, use the environment variables above.

## Paths

Human output uses project-relative paths by default:

```text
force-app/main/default/classes/RefinementService.cls:12:18
```

Verbose and debug output may show absolute paths.

---
pageType: reference
canonicalTask: /guide/automation
---

# Exit codes

Glade uses exit status for automation. Scripts should trust the process status first, then read JSON fields when they need detail.

Implemented in built-in commands:

| Code | Meaning | Example |
| ---: | --- | --- |
| 0 | Success | `glade test` with every selected test passing. |
| 1 | Command failure, including diagnostics, test failures, and most usage errors | `glade check` with an error diagnostic; `glade test` with a failed assertion; `glade doctor` in a project with no `glade.yml`. |
| 2 | Unknown top-level command | `glade bogus` |
| 3 | Config discovery failure where explicitly reported by config commands | `glade config validate --project .` with no `glade.yml`. |

`glade test` returns `1` for unsupported test outcomes: those outcomes count
as test errors. Inspect the JSON summary and per-test status. A zero-test run
can return `0`, so success does not by itself establish test coverage.

Plugins may return their own process status.

## Reserved codes

The broader taxonomy reserves these codes. Commands do not map to them
consistently today. Do not use them to classify a failure; read the command
diagnostics.

| Code | Reserved for |
| ---: | --- |
| 4 | Unsupported runtime boundaries |
| 5 | External dependencies |
| 70 | Internal errors |
| 130 | Interruption |

## Read the status

```bash
glade check --project .
echo $?

glade test --project . --json --no-progress > glade-test.json
echo $?
```

Commands using a result envelope repeat the exit code. Early failures may
produce no JSON, so check the process status before parsing stdout:

```json
{
  "schemaVersion": "1.0",
  "command": "test",
  "status": "failed",
  "exitCode": 1
}
```

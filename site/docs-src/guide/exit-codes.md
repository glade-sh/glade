---
pageType: reference
canonicalTask: /guide/automation
---

# Exit codes

Use the process status to decide whether a Glade command succeeded. Read the
JSON document for diagnostics and details.

| Code | Meaning |
| ---: | --- |
| 0 | Success |
| 1 | Command failure, including compile diagnostics, runtime or internal errors, and stopped test runs |
| 2 | Invalid command, arguments, flags, or output mode |
| 3 | Missing Glade configuration reported by config commands |
| 100 | Apex test failure, including a selected test invalidated by a dependency signature |

Other compile-only test runs and unsupported test runs return `1`. An empty test selection
can return `0`. Inspect the summary and the per-test outcomes. Installed
plugins can report their own status codes.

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

With `--json`, stdout contains one JSON document even when setup fails.
Versioned result envelopes carry the process status in `exitCode`.

```json
{
  "schemaVersion": "1.0",
  "command": "version",
  "status": "failed",
  "exitCode": 2,
  "diagnostics": [{"severity": "error", "message": "unknown flag \"--bad-flag\""}]
}
```

```bash
glade test --project . --json --no-progress > glade-test.json
echo $?
```

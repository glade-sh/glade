Of the 24 production Go packages changed from `v0.3.16` to `761a77`, these ten led both by churn and by uncovered changed lines still present at `481bd978`. Storage led churn with 18,054 lines added or deleted, followed by VM (10,115) and DML (3,759). Each entry gives baseline misses, package statement coverage before → after, and newly covered changed lines.

- `vm` 1,216 missed · 77.181% → 77.236% · +63 lines. `dml` 846 missed · 71.904% → 72.036% · +36 lines.
- `sema` 359 missed · 84.252% → 84.359% · +34 lines. `storage` 343 missed · 75.973% → 76.150% · +36 lines.
- `soql` 267 missed · 82.967% → 83.581% · +52 lines. `server` 264 missed · 80.049% → 80.082% · +5 lines.
- `apextest` 229 missed · 86.940% → 87.174% · +41 lines. `visualforce` 105 missed · 85.042% → 85.093% · +7 lines.
- `gladecli` 59 missed · 80.641% → 80.660% · +2 lines. `typesys` 11 missed · 85.590% → 85.657% · +3 lines.

Fixed two Salesforce mismatches. Bulk API 2.0 ingest job responses now include the CSV `columnDelimiter`. Saved-class queries on unavailable `AuthProvider` flow-default fields now show the native multiline excerpt and caret at column 8 for the captured projections.
All 17 added or strengthened tests passed. Combined statement coverage rose from 79.142% to 79.244%, with 279 of 3,699 previously uncovered changed lines now covered. The `go test -cover` measurements use full suites for both production fixes and merged baseline and new-test profiles elsewhere. Existing suite failures and two release-data guard findings were present on the base.

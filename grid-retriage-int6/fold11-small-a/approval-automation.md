# Approval process result message length

Chunk 11 holds the `mixed_early` approval submission test at API 50.0 through
68.0. Exact replay compared 19 keys, fixed 19, and left none open.

The native test-result message is 3975 characters. The approval rows are
correct; the native message stops inside the last entry, at "First
exception". Native results hold at most 4000 characters of
`System.AssertException: <message>`, which leaves 3976 message characters.
Here character 3976 is a space, and the native result drops it. Another 80
native rows in the grid chunks stop at exactly 3976 characters.

Glade reported the full 4118-character message. The `tests` rows of
`glade test --json`, which the replay compares with the native result, now
apply the 4000-character cap to Apex exception results and trim the spaces
left at the cut. The capture holds only ASCII `System.AssertException` results
over the limit, so untyped messages are not cut.

Only those rows change. The `data` run in the same output, console output,
JUnit, annotations, editor diagnostics, the daemon protocol, and the saved
`dev test` artifacts that `report` reads keep the full message.

Focused tests: `go test ./internal/testreport -run
'^TestNativeResultMessageKeepsNativeLength$'` and `go test ./internal/gladecli
-run '^(TestTestJSONRowsCapNativeResultMessage|TestDevTestAndReportShowKeepFullFailureMessage)$'`.

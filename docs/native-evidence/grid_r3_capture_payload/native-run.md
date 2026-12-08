# Native query payloads

The versioned rows reuse native Developer scratch-org observations whose source
and org configuration matched the replay. The ordered-name and admin child
projection scenarios each have one row for every source API from 50.0 to 68.0.
Only the Name, Id DESC ordering has a total order. The admin projection records
two children and normalizes record identifiers. The separate restricted
`c11_q345` control records one child at API 67.0.

The zero-width relative date follow-up ran on November 26, 2026. The
`zeroWeek.apex` program ran as anonymous Apex and as a saved test at APIs 50,
55, 62, 67, and 68. The `emptyRange.apex` program ran on both routes at APIs
62, 67, and 68. Anonymous runs rolled back fixture writes before logging the
result. Test runs reported the result in an assertion. The native user used
`en_US` and `America/Los_Angeles`. Replay pins the clock to noon UTC on the
same local date.

Each zero-week value lists ordered Date labels followed by Datetime labels.
The empty-range counts cover `=`, `!=`, `<`, `<=`, `>`, and `>=`. The Date
comparisons return every row, including a null Date, even under `NOT`.
Datetime comparisons use the calendar boundary. The captured values are in
`org.tsv`.

[Captured rows](../../../internal/apextest/testdata/conformance/grid_r3_capture_payload/org.tsv)

# Hosted heap sample controls

Captured on 2026-11-28 in a disposable Developer scratch org at Apex APIs 62.0
and 67.0. The scratch org was deleted after the capture.

The String probe constructs a PageReference for `/x`, saves a heap sample, and
keeps `abcdefghij` and a one-character substring live for the second sample.
It compares `substring(0, 1)` with `substring(1, 2)` in separate executions.
The initial capture recorded 124 bytes of growth for each anonymous variant.
Repeated execution of the exact anonymous source in two disposable Developer
scratch orgs reported 19 bytes for each variant at both APIs. Saved test
methods also reported 19 bytes for both variants at both APIs. The table
records the repeated absolute growth, and the test checks both variants
against it. Both scratch orgs were deleted.

Each saved Queueable test enqueues the same job and calls a helper that invokes
`Test.stopTest()`. The helper runs as a standalone statement, as the only map
literal value, or as the second literal value after an integer entry. The job
samples its heap as its first statement and writes the result to a test Account.
All three methods reported 1220 bytes at API 62.0 and 1225 bytes at API 67.0. The
table records each map arm's difference from the standalone helper within the
same API. This probe uses the saved test route because it needs `Test.startTest()`.

The explicit platform-event delivery probe was repeated in a disposable
Developer scratch org at APIs 62.0 and 67.0. A saved test calls a helper
containing Test.getEventBus().deliver() either on its own or as the second
value in a map literal after an integer entry. The subscriber samples its
heap as its first statement and records the sample in a test Account. Both
arms reported 800 bytes at each API. The table records the difference.

The cross-version map probe uses a 10,000-character key in a map literal whose
value comes from a saved API 61.0 helper. The helper samples
its heap with and without constructing and discarding a temporary map.
Both arms reported 10201 bytes in anonymous execution at APIs 62.0 and
67.0. In saved tests both arms reported 10505 bytes at API 62.0 and 10510
bytes at API 67.0. The table records the difference within each route and
API.

The PageReference payload probes construct a reference for /x before the
first sample. They then put a 250,000-character ASCII header or set a
cookie with a 2,000-character ASCII value. Each probe reads the payload
back through the reference after the second sample and asserts its
length. Both probes reported 8 bytes of growth in anonymous Apex and
saved tests at APIs 62.0 and 67.0.

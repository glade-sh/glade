# Application menu counts with sharing

On 2026-11-30 UTC, a fresh Developer scratch org received the synthetic
SampleDesk Lightning app, the hidden Standard User profile setting, and the
app-and-tab permission set from the application menu visibility fixture.
The org was deleted after capture.

MenuInventorySharingProbe.cls ran as synchronous, isolated named Apex tests
at class APIs 62.0, 67.0 and 68.0. The `with sharing` test class inserted a
Standard User and used `System.runAs` to run equivalent inline list and
`COUNT()` queries with `WITH SYSTEM_MODE`. The app predicate was the same
for both queries. The test recorded the list size and count in order.
The unassigned user observed two zeros. Assigning the permission set gave the
user a list and count of one at each API. The existing inventory probe on the
same deployment also observed the app absent from all three projections for
the unassigned user at each API.

The membership rule is exercised inside `System.runAs` in an Apex test.
Execute Anonymous cannot enter that test-only user context.

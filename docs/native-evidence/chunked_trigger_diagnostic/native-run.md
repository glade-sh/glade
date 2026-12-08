Captured 2026-11-30 in Salesforce Developer scratch orgs.
Source and request versions were 62.0 and 67.0.

Deploy the retained project at each version, run anonymous.apex via Execute
Anonymous, and run ChunkDiagnosticTest.observe via Apex test run. The
anonymous debug message and the intentional test assertion each transport
the JSON array after OBS|. Decode native log escaping before reading JSON.

Each route exercises statement DML, Database DML with allOrNone true, and
partial Database DML. Insert and update each cover before- and after-trigger
exceptions, with 3 rows as a single-chunk control and 202 rows to reach a
second chunk. Only the last record causes the trigger to throw.

Atomic observations report the message's first row, getDmlIndex() values,
and the status code. Partial observations report failed SaveResult positions
and the status code. All scratch orgs created for the capture were deleted.

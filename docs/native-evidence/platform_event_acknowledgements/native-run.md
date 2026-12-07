# Platform event publication acknowledgements

The source is the named Apex test in `internal/apextest/testdata/conformance/share_mdt_event_runas`, `EvtProbeTest.evt`. It publishes one `BatchApexErrorEvent`, calls `Database.insertImmediate` on a second, and attempts ordinary insert on a third. Its deliberate assertion reports all three outcomes.

The rows in the fixture’s `acknowledgements/org.tsv` retain the native method, status, exception type and complete assertion message. Rows labelled `chunk-00.jsonl` come from the `native` field for probe `remaining-0dc90d0ce25137a6bd20a62c` in `grid-retriage-int6/chunks/chunk-00.jsonl` at commit `5c5dde830e4d1d12ff5f9bb42af1484f826b1e01`. Source line numbers identify each observation. The exact native outcome hashes for APIs 50–66 are in `advisor/oracle/grid-scheduled-batch-identities/comparison.tsv`. The other three rows come from the parent fixture's independent November 22, 2026 capture at APIs 62, 66 and 67. Its capture times are in the fixture’s `RUN-FACTS.txt`.

At APIs 50–66 each accepted operation has one `OPERATION_ENQUEUED` acknowledgement carrying a lowercase UUIDv4. All 38 captured UUIDs are distinct, including those in independent executions at the same API. At APIs 67 and 68 both operations return failed save results. Ordinary insert raises the same DML exception at all 19 versions.

On December 2, 2026, two independent CLI runs of the parent fixture at each source API reproduced the collision on `481bd978734143cf23a5b74ae4d25d65e2d151eb`. The 68 successful operations returned just two distinct UUIDs. The regression compares the complete method outcome and checks the format and uniqueness of every successful acknowledgement across executions.

With fresh event UUIDs, the same 38 CLI runs returned 68 distinct UUIDv4 acknowledgements. At each API, the remaining assertion text, method, status and exception type matched the native observation.

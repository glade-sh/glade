# Event enqueue acknowledgments

The saved test method `EvtProbeTest.evt` publishes a BatchApexErrorEvent, calls insertImmediate on another event, and attempts direct DML on a third. Its intentional assertion carries both save results and the DML outcome.

The native results in `enqueue-results.tsv` for APIs 50.0–66.0 and 68.0 come from the original fixture observations in `grid-retriage-int6/chunks/chunk-00.jsonl` at commit `5c5dde830e4d1d12ff5f9bb42af1484f826b1e01`, probe `remaining-0dc90d0ce25137a6bd20a62c`. The 67.0 result and independent 62.0 and 66.0 runs come from this fixture's `org.tsv`, lines 4, 2 and 3 respectively. Each row retains the native exception type and full assertion message.

Both publications succeeded through 66.0. Each returned a distinct UUIDv4 as the OPERATION_ENQUEUED message, including across the two runs at the same API. At 67.0 and 68.0 both save results reported CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY. Direct DML threw System.DmlException at all 19 APIs.

[Fixture and native assertion rows](../../../internal/apextest/testdata/conformance/share_mdt_event_runas/)

The archived Glade hashes record the deterministic baseline. Each successful API also runs twice in the local regression test, which compares both acknowledgments with the native assertion and checks for UUID reuse across executions. [Per-version replay](../../../internal/apextest/testdata/conformance/share_mdt_event_runas/evt-replay.tsv)

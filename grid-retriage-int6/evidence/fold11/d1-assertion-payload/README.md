# d1-assertion-payload

Compared 67 exact keys. Fixed 29. Still open 38. Already equal on the baseline 0.

The baseline was built at `3c74e07a3c6989cfce82093fc70da502ece953a5`. Both runs used the checkout’s debug overlay, per-chunk manifests and exact API selections. The comparisons use `oracle-diff.py` on the observed native and replay outcomes, as in `replay_chunk.py`. The row-key TSV SHA-256 is `cdf6fd3705a50c0ef2df248ac0f0af6614599ce756785ce022df4f4584479fed`.

The [observations](observations.jsonl) group identical outcomes from the same probe and chunk and list every API version in each group. Each row includes the native, baseline and candidate payloads.

## Findings

- The NEXT_WEEK assertions contain the calendar date of the Salesforce run. Glade projects use a deterministic clock. The same locale fixture has a separate dated capture and a controlled replay in `internal/apextest/soql_clock_c14_conformance_test.go`.
- The PDF assertion includes byte length, sampled heap and CPU time. The native PDF measured 974 bytes. Heap increased from 311 bytes at API 66 to 316 at API 67. CPU time varies by run. For example, `internal/apextest/testdata/conformance/hosted_page_content_routes/org.tsv` reports 15 and 13 ms at APIs 62 and 67, where this grid reports 7 ms at both. Glade uses its local PDF renderer and work-based CPU governor.
- The child/finalizer payload contains both successful effects. Their serialized key order depends on the Account readback query. The query selects Name and Description, filtering on a Name prefix.
- The legacy mocked HTTP callout runs after insert and rollback in a saved helper, with its savepoint still active. The native API 50–59 assertion reports a CalloutException with all three message predicates false. The controls include the API 60 transition.

## Regression coverage

The pre-fix regression returned child before finalizer at APIs 50 and 68 and set the pending-work predicate at 50 and 59. The PDF regression measured 93 bytes at 50 and 66 and 98 at 68, against native 311, 311 and 316. The API 67 control already matched. The fix covers the non-index-covered readback, rollback inside the synchronous helper, and heap sampling of the Blob handle and map under construction.

The strict comparison closed all 19 child/finalizer keys and all 10 rollback keys. All 19 PDF heap samples now match native. The remaining PDF differences are CPU time and returned byte length (966 locally, 974 native). The other 19 open keys retain the calendar-date difference.

## Focused candidate checks

- `internal/apextest` passed `TestAssertionPayloadNativeSavedMethodRoutes`, `TestCalloutRollbackVersionNativeConformance`, `TestDefaultOrderRestNativeConformance`, `TestGridInt6CalloutReleaseNativeConformance`, `TestLegacyQueueableCalloutReleaseNativeConformance`, `TestHostedPageContentIsTestNativeRoutes`.
- `internal/soql` passed `TestDefaultParentOrderShapes`, `TestDefaultOrderLimitOffsetWindows`, `TestDefaultOrderCapturedTextsMatchStoredTexts`.
- `internal/vm` passed `TestHostedHeapAllocationsNativeConformance`.

## Replay binaries

- Baseline SHA-256 `c0151a229f9c1df71b79e4aa24f23a0b8a23def7641e39e0628b791022ff0c03`
- Candidate SHA-256 `613b93fb77326c9d1e538351e5698d642aee12624fba00ba2fecf0405ec87f4f`

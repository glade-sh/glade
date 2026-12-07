# Scheduled batch identity and event observations

The exact replay compared **84** probe/API keys. **0** changed from different to equal and **84** remain different. The scheduled batch ID gained the native checksum in **57** keys. The original native captures contain the generated IDs and UUIDs from their own runs.

| Test route | Source APIs | Keys | Native observation and candidate result |
| --- | --- | ---: | --- |
| Direct three-argument scheduleBatch | 50–68 | 19 | Submission and stop succeed. The control records a complete callback marker. The returned CronTrigger ID now has 18 characters. The generated value differs. |
| Three-argument scheduleBatch from batch finish | 50–68 | 19 | The finish callback records acceptance and completion. Its nested CronTrigger ID now has 18 characters. The generated value differs. |
| Four-argument scheduleBatch with scope 2001 | 50–68 | 19 | The callback stays pending at stop. The returned ID now matches the queried WAITING row's 18-character ID. The capture uses REST v68.0 in the row URL and the grid runner uses its v65.0 default. |
| BatchApexErrorEvent publish, insertImmediate and ordinary insert | 50–66 | 17 | The baseline and candidate both enqueue the first two operations with one OPERATION_ENQUEUED acknowledgment each. Their UUIDs differ from the capture. Ordinary insert raises the same System.DmlException. |
| Event delivery, second delivery and stopTest | 67–68 | 10 | Five methods raise System.QueryException on both sides. The archive reports a missing tmpVar1 bind. The replay reports an inaccessible Phase__c field in the observer query. |

The direct control writes its callback marker in the test body. Only the finish case observes scheduling from inside a batch callback. The oversized case separately observes the returned ID, the queried row ID, and its REST URL. The archived replay candidate converted the ID at the return boundary. The current VM preserves the `String` result and adds the checksum when serializing an Apex `Id`. The focused regression checks the serialized checksum before the conformance comparison normalizes identities.

The event fixture queries its log after delivery. Independent API 67 native captures with the fixture permissions assigned reached the observer payload on all five routes. The archived errors do not establish a change to subscriber execution or user context. See [the dedicated API 67 observations](../../../internal/apextest/testdata/conformance/platform_event_flow_elements/extended/native/api67/org.tsv) and [the related observer investigation](../grid-flow-harness/README.md).

A scratch-org rerun covered both overloads in anonymous, named, and `@IsTest` Apex at each API from 50 through 68. All 114 observations reported 15 characters for the `String` return and its serialized form. Assigning the result to `Id` produced 18-character JSON that matched the queried `CronTrigger.Id`. The exact `Y8.control` fixture with scope 1 reported the same 18-character match at APIs 62 and 67.

## Replay evidence

The baseline was `3c74e07a3c6989cfce82093fc70da502ece953a5`. The sorted two-column key file has SHA-256 `3cc6fa814c2e79ec6c6a07bd96f915edd251b911767d1ec191fc3387e674ccce`. Each key matched one line in its original native chunk. Each binary ran 76 chunk/version groups using that chunk's manifest, the group's exact API, and its selected probe IDs.

[comparison.tsv](comparison.tsv) records all 84 source line references, the two exact verdicts and the SHA-256 of each outcome. Hashes use UTF-8 JSON with sorted keys, compact separators and literal Unicode. Verdicts come from the original `oracle-diff.py` comparison on the bound outcomes. [representatives.jsonl](representatives.jsonl) shows both API endpoints of every distinct payload or error shape for each method. Only the display replaces generated CronTrigger IDs and UUIDs with references local to each outcome. The labels retain ID width and repeated references.

The regression commit is `dc7fa0984a25a55b9a1222cd8640d99e94585df8`. Running `TestAsyncLifecycleC14NativeConformance` at that commit produced six checksum assertion failures across the three scheduling routes at API 62.0 and 67.0.

The archived candidate runtime commit is `f5116c4b5477a13720be07734b45ad8c46e28178`. The baseline overlay's SHA-256 is `c0151a229f9c1df71b79e4aa24f23a0b8a23def7641e39e0628b791022ff0c03`. The candidate overlay's SHA-256 is `330f00953e435b623274c828eb64778d7b113653bc5ad81c3aa24a848793abaa`.

The rerun with the current JSON path at `c1a88a3826add76ece097b33af8bc04e26503b4c` reproduced all 84 archived candidate outcome hashes and all 84 exact verdicts. All 57 scheduled IDs in the replay had 18 characters.

The candidate passed the full async lifecycle, batch-finish scheduling and scheduled batch audit conformance tests. Focused VM tests also passed for CronTrigger ownership, shared-org job identity, pending batches at stopTest, and both stored and queued aborts. The repository preflight reports the runtime cache ABI bump as outstanding. The contributor guide assigns `testRuntimeCacheABI` to the release cut.

The repository-wide guard reported findings in three checks for campaign text and public release data. All reported files are present with identical content on the pinned baseline, and none is part of this change.

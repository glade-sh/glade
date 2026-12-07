# Synchronous checkpoint and throw

Compared 38 exact probe/API pairs against the original native observations. The pinned baseline matched 0. The candidate fixed 0. 38 full-payload differences remain. All pairs produced terminal observations.

The baseline omitted an initialized Apex helper class from strict statement checks while including its byte in the explicit sample at APIs 62 and 67. The existing native fixture in internal/apextest/testdata/conformance/heap_throw_point/org.tsv reproduces the discrepancy independently. The new regression failed with 2,500,178 bytes of list growth and 2,500,346 bytes of map growth from the 499-entry checkpoint to the throw. Native observed 2,500,179 and 2,500,347 bytes respectively.

The initialized-class charge now participates in the common heap overhead used by cached and uncached statement checks. The sampler includes that charge once. The exception remains System.LimitException. Native start and throw readings both increase by ten bytes at API 67. The candidate’s absolute seed offset is 263 bytes at APIs 62 and 67 and 264 bytes at the other grid versions. The native grid omits the stack. Its paired checkpoints and throw bytes support the same allocation interval across these versions. The remaining absolute offset is already present at the first sample. All four previously inconsistent growth comparisons now agree, while all 38 literal exception messages still differ.

| Candidate finding | Pairs |
| --- | ---: |
| throw growth equal | 38 |

## Evidence

[comparison.tsv](comparison.tsv) binds each exact probe and API to its original chunk, both comparison results, and the SHA-256 of each complete outcome. Numeric triples list native, pinned baseline and candidate in that order. [outcomes.jsonl](outcomes.jsonl) stores each distinct payload once. The payload digests cover canonical sorted JSON encoded in UTF-8 with compact separators.

The baseline source is `3c74e07a3c6989cfce82093fc70da502ece953a5`. Overlay SHA-256 values are `c0151a229f9c1df71b79e4aa24f23a0b8a23def7641e39e0628b791022ff0c03` for baseline and `f679d0fd270d22d719f3911d23cd01a59bda244352577dd40543596da3581779` for candidate. Both were built with grid-retriage-int6/tools/build-oracle-glade.py. Each chunk and version ran through oracle-glade-fast.py using its original manifest, --versions and the corresponding --ids selection. The comparisons use oracle-diff.py's compare function as in grid-retriage-int6/replay_chunk.py. The original observations reside in grid-retriage-int6/chunks and the manifests in grid-retriage-int6/oracle-root. The first two columns of comparison.tsv reproduce the supplied, checksum-verified row keys.

The candidate passed TestSyncHeapGrowthFromCheckpointToThrow, TestStrictHeapLimitThrowsNativeMessageAboveThreshold, TestStrictHeapPricedDifferential and TestStrictHeapRoutesMatchFullWalk.

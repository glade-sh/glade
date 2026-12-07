# Fixture heap readings

Compared 375 exact probe/API pairs against the original native observations. The pinned baseline matched 0. The candidate fixed 0. 375 full-payload differences remain. All pairs produced terminal observations.

The 228 list, map and Blob growth rows record a first sample, five checkpoints and the last sample. The comparison records each absolute value. Subtracting each runtime’s first sample gives the same growth at all five checkpoints and at completion. List and map reach the final checkpoint with 499 entries. Blob reaches the checkpoint with 500 entries and completes the longer run with 600. The retained payload is 100,001 bytes.

The other 147 rows read the absolute heap once in Batch start, execute, finish or Scheduled Apex. Their completion, reported caps and other counters can be checked independently in the saved payloads. The callbacks supply no before/after pair for an allocation. CPU samples vary as well. The two independent native heap-throw captures for the same source at APIs 62 and 67 differ in their initial footprint by 816 bytes. These observations supply no common byte count to add to a transaction.

| Candidate finding | Pairs |
| --- | ---: |
| checkpoint | 228 |
| different CpuTime,HeapSize | 101 |
| different HeapSize | 46 |

## Evidence

[comparison.tsv](comparison.tsv) binds each exact probe and API to its original chunk, both comparison results, and the SHA-256 of each complete outcome. Numeric triples list native, pinned baseline and candidate in that order. [outcomes.jsonl](outcomes.jsonl) stores each distinct payload once. The payload digests cover canonical sorted JSON encoded in UTF-8 with compact separators.

The baseline source is `3c74e07a3c6989cfce82093fc70da502ece953a5`. Overlay SHA-256 values are `c0151a229f9c1df71b79e4aa24f23a0b8a23def7641e39e0628b791022ff0c03` for baseline and `f679d0fd270d22d719f3911d23cd01a59bda244352577dd40543596da3581779` for candidate. Both were built with grid-retriage-int6/tools/build-oracle-glade.py. Each chunk and version ran through oracle-glade-fast.py using its original manifest, --versions and the corresponding --ids selection. The comparisons use oracle-diff.py's compare function as in grid-retriage-int6/replay_chunk.py. The original observations reside in grid-retriage-int6/chunks and the manifests in grid-retriage-int6/oracle-root. The first two columns of comparison.tsv reproduce the supplied, checksum-verified row keys.

The candidate passed TestStrictHeapGrowthMatchesNative, TestHeapGrowthSourceNativeConformance, TestBatchLimitC09NativeConformance and TestScheduledLimitC09NativeConformance.

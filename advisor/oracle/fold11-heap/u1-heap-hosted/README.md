# Hosted allocation measurements

Compared 342 exact probe/API pairs against the original native observations. The pinned baseline matched 0. The candidate fixed 335. 7 full-payload differences remain. All pairs produced terminal observations.

Each test takes its first heap sample before the page operation or App Analytics call. A same-class helper takes the second sample inside a map literal. The route variants use a page token or a PageReference constructor, direct calls or a separate renderer, and getContent or getContentAsPDF. The native page operation throws a VisualforceException. App Analytics returns void. The recorded assertion carries the complete outcome of each operation.

Saved-test measurements support the existing page, exception and enum allocation accounting across APIs 50–68 when entry and helpers run at the same API. The expression also retains its partially constructed map. The higher frame cost first appears at API 67. Other hosted operations retain their existing coverage. The isolated measurements in internal/vm/testdata/hosted_heap_allocations/org.tsv and the exact messages in the new saved-project regression cover complementary portions of the operation.

Remaining full-payload differences are tabulated below. A simulator can report the same allocation and a different CPU time for that operation.

| Candidate finding | Pairs |
| --- | ---: |
| different cpuMs | 7 |
| equal | 335 |

## Evidence

[comparison.tsv](comparison.tsv) binds each exact probe and API to its original chunk, both comparison results, and the SHA-256 of each complete outcome. Numeric triples list native, pinned baseline and candidate in that order. [outcomes.jsonl](outcomes.jsonl) stores each distinct payload once. The payload digests cover canonical sorted JSON encoded in UTF-8 with compact separators.

The baseline source is `3c74e07a3c6989cfce82093fc70da502ece953a5`. Overlay SHA-256 values are `c0151a229f9c1df71b79e4aa24f23a0b8a23def7641e39e0628b791022ff0c03` for baseline and `f679d0fd270d22d719f3911d23cd01a59bda244352577dd40543596da3581779` for candidate. Both were built with grid-retriage-int6/tools/build-oracle-glade.py. Each chunk and version ran through oracle-glade-fast.py using its original manifest, --versions and the corresponding --ids selection. The comparisons use oracle-diff.py's compare function as in grid-retriage-int6/replay_chunk.py. The original observations reside in grid-retriage-int6/chunks and the manifests in grid-retriage-int6/oracle-root. The first two columns of comparison.tsv reproduce the supplied, checksum-verified row keys.

The candidate passed TestHostedHeapAcrossAPIVersions, TestHostedHeapAllocationsNativeConformance, TestHostedPageContentIsTestNativeRoutes and TestHostedBoundaryContentProjectIsTestRoutes.

# Heap growth after Blob.toPdf in a saved Apex test

Compared 6 supplied keys for APIs 50–55. The candidate matches native heap growth on all 6. **0 full payloads fixed, 6 still open.** Both baseline and candidate returned a Blob and produced the expected capture assertion.

| Chunk | API | Heap growth in bytes (native / baseline / candidate) | PDF size in bytes (native / candidate) | CPU in ms (native / candidate) |
| --- | --- | --- | --- | --- |
| 05 | 50.0 | 311 / 93 / 311 | 974 / 966 | 7 / 0 |
| 05 | 51.0 | 311 / 93 / 311 | 974 / 966 | 9 / 0 |
| 05 | 52.0 | 311 / 93 / 311 | 974 / 966 | 8 / 0 |
| 05 | 53.0 | 311 / 93 / 311 | 974 / 966 | 8 / 0 |
| 05 | 54.0 | 311 / 93 / 311 | 974 / 966 | 9 / 0 |
| 05 | 55.0 | 311 / 93 / 311 | 974 / 966 | 12 / 0 |

The test renders `Synthetic boundary input.`, reads the Blob size, and leaves the Blob's local scope. A helper on the same class samples the heap while building a map. Accounting for the retained Blob handle and the live map operands reproduces the native delta. The original chunk records 311 bytes at APIs 50–66 and 316 at APIs 67–68. The focused regression covers APIs 50, 51, 66, 67, and 68. Before the fix it reported 93 bytes at 50, 51, and 66, and 98 at 68. API 67 already matched.

The grid records PDF length only for this input. It supplies no document bytes to identify the rendering difference. The native CPU sample also varies across captures of the same operation at the same API. At API 62 the grid recorded 7 ms and the hosted-route fixture recorded 15 ms. Both captures agree on heap growth and PDF size. [Hosted-route observations](../../../../internal/apextest/testdata/conformance/hosted_page_content_routes/org.tsv)

## Replay evidence

[comparison.jsonl](comparison.jsonl) records the unmodified native, pinned-baseline and candidate outcomes and both full-payload verdicts for each supplied key. Each row is bound by probe and version to [chunk 05](../../../../grid-retriage-int6/chunks/chunk-05.jsonl) and its [manifest](../../../../grid-retriage-int6/oracle-root/manifest-chunk-05.jsonl). The API 55 row ends after the signature field. Its probe, version and original chunk uniquely identify the native capture.

The pinned baseline is `3c74e07a3c6989cfce82093fc70da502ece953a5`. Both binaries were built with `build-oracle-glade.py`. Each chunk/version pair ran through `oracle-glade-fast.py` with its own TSV-derived IDs file. The comparisons use `oracle-diff.py`'s full-outcome comparator as in `replay_chunk.py`.

The overlay SHA-256 digests are `c0151a229f9c1df71b79e4aa24f23a0b8a23def7641e39e0628b791022ff0c03` for baseline and `0ad076d6d1a9eec014f1a300d8e042d962035e6b03c1b94125130806f85895da` for candidate. The exact-key replay used the candidate built on group commit `644a1a54964cac37124a51cfe0003f9579905e29`. The focused project tests passed, including all five PDF heap regression cases and the existing hosted-route assertions.

# Async checkpoint and throw

Compared 76 exact probe/API pairs against the original native observations. The pinned baseline matched 0. The candidate fixed 0. 76 full-payload differences remain. All pairs produced terminal observations.

Each of the four continuations raises System.LimitException before the completion assertion. Each comparison row names the independent checkpoint probe with the same API, collection and async route. The 499-entry checkpoint is followed by 2,500,179 bytes of growth for a list and 2,500,347 for a map. The growth holds for both Future and Queueable execution. Native and Glade both add ten bytes to the absolute throw reading at API 67.

The native absolute throw is 383 bytes higher in a Future and 421 bytes higher in a Queueable. The corresponding transaction starts already differ by these amounts. The grid captures the exception type and message. It has no native stack or single-byte threshold search. The observed checkpoint-to-throw growth is already reproduced by the baseline.

| Candidate finding | Pairs |
| --- | ---: |
| throw growth equal | 76 |

## Evidence

[comparison.tsv](comparison.tsv) binds each exact probe and API to its original chunk, both comparison results, and the SHA-256 of each complete outcome. Numeric triples list native, pinned baseline and candidate in that order. [outcomes.jsonl](outcomes.jsonl) stores each distinct payload once. The payload digests cover canonical sorted JSON encoded in UTF-8 with compact separators.

The baseline source is `3c74e07a3c6989cfce82093fc70da502ece953a5`. Overlay SHA-256 values are `c0151a229f9c1df71b79e4aa24f23a0b8a23def7641e39e0628b791022ff0c03` for baseline and `f679d0fd270d22d719f3911d23cd01a59bda244352577dd40543596da3581779` for candidate. Both were built with grid-retriage-int6/tools/build-oracle-glade.py. Each chunk and version ran through oracle-glade-fast.py using its original manifest, --versions and the corresponding --ids selection. The comparisons use oracle-diff.py's compare function as in grid-retriage-int6/replay_chunk.py. The original observations reside in grid-retriage-int6/chunks and the manifests in grid-retriage-int6/oracle-root. The first two columns of comparison.tsv reproduce the supplied, checksum-verified row keys.

All eight executable Future and Queueable checkpoint-to-throw growth cases at APIs 62 and 67 passed on the candidate and with the five VM files restored to the baseline. The async growth test was removed after this check. Async governor defaults remain covered by TestG12GovernorDefaultsNativeConformance.

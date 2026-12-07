# Object identity hash

The chunk 00 replay compared two keys for `json-f40719b6cd7eeb6e0fe4de6f`. Both remain open in the exact comparison. Zero keys were fixed.

| API | Chunk 00 line | Native first / again | Native other | Glade first / again | Glade other |
| --- | ---: | ---: | ---: | ---: | ---: |
| 53.0 | 701 | 408105962 | 1932235900 | 3241 | 3242 |
| 54.0 | 702 | 1521034323 | 696592538 | 3241 | 3242 |

The Apex test calls `System.hashCode` twice on one instance, then once on a second instance of the same empty class. The exception type, method, status and payload keys agree. Both runtimes return the first hash again and give the second instance a different hash in these observations.

At API 62.0, the same test shape returned 1545103651 for the first object in the grid and 1867679500 in the independent conformance capture. The captures establish the within-execution relationship. They supply no repeatable integer that the VM could use to match a separate execution.

The original rows are in `grid-retriage-int6/chunks/chunk-00.jsonl`. The source and shape are bound by `grid-retriage-int6/oracle-root/manifest-chunk-00.jsonl`. The independent capture is case `C126HASH_005` in `internal/apextest/testdata/conformance/expression_identity_hash.json`.

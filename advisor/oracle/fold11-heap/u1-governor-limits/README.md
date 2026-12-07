# Governor counters and CPU samples

Compared 43 exact probe/API pairs against the original native observations. The pinned baseline matched 0. The candidate fixed 0. 43 full-payload differences remain. All pairs produced terminal observations.

In 38 captures, each debug payload contains 151 consecutive observations. The empty insert leaves the DML counter at zero. Each of the following 150 inserts advances it by one and the cap stays at 150. One method passes and the other returns its observation in a System.AssertException as well as debug. The native grid capture encodes the debug delimiter as an HTML entity and ends the long assertion message within the sequence. Each row retains the original text and records its length.

Every captured nonempty insert advances native CPU. The full 150-insert sequence takes 842–1,367 ms in the passing method and 858–1,478 ms in the assertion method. Glade’s work counter charges one microsecond per instruction or row and reports integer milliseconds. It under-reports these sequences. The independent captures in internal/vm/testdata/conformance/dml_statement_sequence/native also give different millisecond series at the same API for the same source. No fixed CPU charge reproduces these observations or establishes a CPU exhaustion boundary.

The five Scheduled Apex rows observe zero native CPU at APIs 59, 60, 64, 65 and 68, together with an absolute heap reading of 766 bytes. The same source at the other 14 grid versions reports one millisecond. These are single samples. The callback completes and reports caps of 10,000 ms and 10,000,000 bytes. The baseline full-payload failures are captured for all 43 keys. The measurements establish no repeatable API gate for timing or an allocation delta for the callback.

| Candidate finding | Pairs |
| --- | ---: |
| CPU samples and capture formatting | 38 |
| different CpuTime,HeapSize | 5 |

## Evidence

[comparison.tsv](comparison.tsv) binds each exact probe and API to its original chunk, both comparison results, and the SHA-256 of each complete outcome. Numeric triples list native, pinned baseline and candidate in that order. [outcomes.jsonl](outcomes.jsonl) stores each distinct payload once. The payload digests cover canonical sorted JSON encoded in UTF-8 with compact separators.

The baseline source is `3c74e07a3c6989cfce82093fc70da502ece953a5`. Overlay SHA-256 values are `c0151a229f9c1df71b79e4aa24f23a0b8a23def7641e39e0628b791022ff0c03` for baseline and `f679d0fd270d22d719f3911d23cd01a59bda244352577dd40543596da3581779` for candidate. Both were built with grid-retriage-int6/tools/build-oracle-glade.py. Each chunk and version ran through oracle-glade-fast.py using its original manifest, --versions and the corresponding --ids selection. The comparisons use oracle-diff.py's compare function as in grid-retriage-int6/replay_chunk.py. The original observations reside in grid-retriage-int6/chunks and the manifests in grid-retriage-int6/oracle-root. The first two columns of comparison.tsv reproduce the supplied, checksum-verified row keys.

The candidate passed TestDMLStatementSequenceNativeConformance, TestCPUTimeNativeConformance and TestScheduledLimitC09NativeConformance.

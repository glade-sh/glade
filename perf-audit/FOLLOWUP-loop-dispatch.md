# Rank 5 follow-up — polling in Apex loops

The empty-body dispatch experiment did not meet the performance gate. The branch retains the interpreter from `9d77076758377cf45f1b860faf714e849daa2991`.

## What was measured

Both polling classes in the pinned Workload D project read the deterministic clock in a `while` condition and execute a 100-iteration integer `for` with an empty body. A Go build overlay wrapped only the call to `executeBlockScopeKeeping` and its signal handling in `if len(inst.Then) != 0` inside `executeFor`. For an empty body the full path scans zero declarations, takes the empty-body return in `enterBindBlock` if called, and executes a child program with zero instructions. That child carries only its source and instruction slice. The guard leaves the loop charge, context polls, condition evaluation, updates and outer clock calls in their original positions.

The base profile of isolated D-C322.M003 contained 262.72 sampled CPU seconds across all phases. Of 47.70 CPU seconds under `executeWhile`, 5.33 were on its condition and 42.37 on its body. Inside `executeFor`, 15.62 seconds went to evaluating its condition, 24.64 to dispatching and executing updates, and 1.35 to the empty-body call. These are cumulative call-site samples. The profile ran separately from the timed comparisons.

## Focused benchmark

`BenchmarkPollingDispatch` compiled the Apex program outside the timer. Each operation created a fresh, strict, trace-disabled VM and ran in a named class context. Ten outer passes polled the clock and each executed 100 integer increments. An Apex assertion checked the final pass count. Both test binaries used the same benchmark overlay. With Go 1.27.4 on Linux amd64, CGO enabled and GOMAXPROCS=1, each binary had a warm-up and ten alternating pairs of fresh processes, 500 ms per sample.

| Metric | Base median | Trial median | Benchstat p |
|---|---:|---:|---:|
| Time per operation | 6.391 ms | 5.835 ms | 0.315 |
| Bytes per operation | 36.49 KiB | 36.49 KiB | 0.528 |
| Allocations per operation | 718 | 718 | 1.000 |

## Equivalence

The scratch test `TestPollingDispatchEquivalence` recorded the base VM observation for each input. The candidate executed the same compiled input and compared the serialized observation byte for byte. All eight cases passed in both modes. The subtests were `bounded`, `clockExit`, `zeroTrips`, `flow` (continue and break), `return`, `updateError`, `budget` and `cancel`.

The comparison covered the result, globals, error type and message, debug messages and events, trace, ordered coverage callbacks, work counts, CPU budget, limit violations and clock state. It also compared instruction count, loop count, CPU charge and clock counters at each context poll. The bounded case executed 1,034 instructions, charged 1,021 loop iterations and emitted 1,035 trace events. The strict-limit case failed after 1,006 instructions and 994 loop iterations. The cancellation case stopped after 73 instructions and 69 loop iterations. The branch contains only this report.

## Workload D

The base and trial CLI ran serially in fresh processes on the same pinned checkout, with GOMAXPROCS=4, coverage, performance counters, a heap profile, an empty initial duration history, `--no-cache` and `--no-serve`. Wall covers process creation through exit. Each row is one run per binary, with base first for the suite and trial first for the method. Allocations are process-wide pprof sampling estimates. Benchstat applies to the repeated focused benchmark above.

| Selection | Wall, base → trial | Allocated GiB, base → trial | Allocated objects, base → trial | Exit, both |
|---|---:|---:|---:|---:|
| All 3,999 methods | 233.032 → 207.464 s | 13.35 → 13.29 | 147,302,301 → 144,064,951 | 100 |
| D-C322.M003 | 118.308 → 121.917 s | 9.49 → 9.53 | 110,865,255 → 113,269,245 | 100 |

The suite ran 10.97% faster in its single pair. The selected method ran 3.05% slower. The repeated focused benchmark did not establish a significant improvement. The trial was dropped.

The audit comparison removed only numeric `durationMs` at the documented envelope, suite and case locations, checked each deletion against the parsed report, and compared the remaining bytes. Both suite runs had 825 passes, 14 failures and 3,160 compile errors. Ordered outcomes and coverage matched. The six warning lines matched in order after removing their leading host timestamps. The complete `System.LimitException` problem for D-C322.M003 matched byte for byte, including type, message, stack frames and stack trace, in both the isolated and suite reports.

| Compared bytes | SHA-256 on both binaries |
|---|---|
| Whole suite, duration fields removed | `03e851c415f618f8d9491afe81f95792cfb68f7b9ab27084bb265289c6f184ba` |
| Isolated method, duration fields removed | `2e525e5156adcdce01dc1db8634322b0d67e3ba976f5eefe73da65c62f24eb6f` |
| Complete failure, flattened case | `de4ea96f53eb1c4c461bc499cedf43669fcf2afedb6b8103829cf01e1e73c96b` |
| Complete failure, suite case | `4f61de22fa6d638ade257f8f80677e09dc916cc65cb231a4369a5e641d567692` |

## Verification

The trial ran in `internal/vm`. The final branch differs from the pinned base only in this report.

| Check | Result |
|---|---|
| `gofmt -l internal/vm` | No files listed |
| `go build -p 2 ./...` | Passed |
| `go vet -p 2 ./internal/vm` | Passed |
| `go test -p 2 -count=1 -timeout=0 -run NativeConformance ./internal/vm` | All 95 top-level tests passed. The existing left_member subtest skipped at API 62.0 and 67.0 |
| `go test -p 2 -count=1 -timeout=0 ./internal/vm` | One failure reproduced on the pinned base. 5,146 top-level tests passed, 8 top-level and 2 nested skips reported by the suite |
| `go test -p 2 ./internal/repoguard -count=1` | Failed on both revisions with seven identical diagnostics |

The guard reported two dated-directory findings in `TestPublicCampaignData` and five capture-material findings in `TestPublicReleaseData`. A separate checkout of the pinned base reproduced all seven lines in order.

The full VM run failed `TestChildRelationshipFilterFeatureListIsComplete`. Running that test alone on the pinned base reproduced its diagnostic that `EinsteinVisits` is missing from the child relationship filter feature list.

Eight VM tests require a separately installed DataWeave engine and Java 17 JDK. The engine was absent and the Cloud proxy returned HTTP 403 for the pinned engine artifact. The suite reported skips for `TestExecDataWeaveScriptResultCarriers`, `TestNestedSOQLAPIVersion66`, `TestNestedSOQLAPIVersion65ThrowsDataWeaveScriptException`, `TestExecDataWeaveScriptErrorThrowsScriptException`, `TestExecDataWeaveExcelOutputErrorThrowsScriptException`, `TestExecDataWeaveMultipleInputsReturnsXMLString`, `TestExecDataWeaveJsonDateFormatPreservesRecipeFieldOrder` and `TestExecDataWeaveRecipeConversionsReturnStructuredValues`.

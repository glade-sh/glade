# Bulk Apex DML performance in v0.40

| Change | Median time per transaction | Bytes per transaction | Allocations per transaction |
| --- | ---: | ---: | ---: |
| Accumulate same-scale rollup SUM inputs in checked fixed-point arithmetic | 52.32 → 42.78 ms (−18.23%) | 17.26 → 12.83 MiB (−25.65%) | 308,109 → 110,063 (−64.28%) |

All three benchstat comparisons had p < 0.001, with ten samples per revision. An earlier integer-only prototype measured 52.26 → 51.34 ms (p = 0.481) and was discarded.

## Workload and method

The baseline was `3c74e07a3c6989cfce82093fc70da502ece953a5`. Both binaries used the same `BenchmarkBulkTriggerDuplicateRollup` in `internal/vm`. One API 67 Apex transaction inserts 100 detail records, attempts a duplicate insert, changes all 100 matching keys, and bulk updates the records. Before-insert and before-update triggers set the detail amounts. Apex assertions check the parent's SUM after both operations (200 and 300), the failed save result and its exact `DUPLICATES_DETECTED` status. Each iteration starts with a fresh VM and org snapshot. The benchmark timer covers Apex execution.

Measurements ran on Linux amd64, AMD EPYC 9V74, Go 1.27.4 with CGO enabled. The initial ten-sample baseline median was 53.80 ms. For the comparison above, both binaries were warmed and pinned to the same logical CPU with `GOMAXPROCS=1`. Five base/head/head/base blocks yielded ten one-second benchmark samples per binary. Profiling ran separately with `-test.benchtime=6s -test.cpuprofile=<cpu> -test.memprofile=<mem>`. Process profiles include fixture setup and benchmark calibration.

## Hotspots

| Baseline application operation | Inclusive CPU, before → after | Inclusive allocated bytes, before → after |
| --- | ---: | ---: |
| Evaluate parent rollups over the affected detail records, `dml.(*Engine).evaluateSummaryFieldBatch` | 25.26% → 10.94% | 26.48% → 2.10% |
| Convert Apex SObjects to DML input records, `vm.(*VM).recordFromValue` | 10.33% → 12.26% | 6.18% → 8.73% |
| Populate the caller's DML result fields, `vm.(*VM).populateDMLResultFields` | 7.98% → 10.00% | 17.27% → 23.38% |

The SUM accumulator alone used 16.26% of baseline CPU. Each accepted fixed-point input has an exact signed 64-bit numerator and a common power-of-ten denominator. A scale change, an overflowing addition or a wider numeric spelling takes the existing rational path with the exact subtotal. Both per-parent and batch evaluation use this accumulator.

### Top five pprof sites by flat share

| Rank | CPU before | CPU after |
| ---: | --- | --- |
| 1 | `runtime.tryDeferToSpanScan` 5.11% | `runtime.tryDeferToSpanScan` 4.72% |
| 2 | `runtime.memclrNoHeapPointers` 3.27% | `runtime.memclrNoHeapPointers` 3.49% |
| 3 | `internal/runtime/maps.memHashAES` 3.07% | `internal/runtime/maps.(*Iter).Next` 3.30% |
| 4 | `internal/runtime/maps.(*Iter).Next` 2.97% | `internal/runtime/maps.memHashAES` 3.30% |
| 5 | `runtime.(*mspan).moveInlineMarks` 2.97% | `runtime.heapArenaOf` 2.26% |

| Rank | Allocated bytes before | Allocated bytes after |
| ---: | --- | --- |
| 1 | `math/big.nat.make` 17.51% | `vm.platformScalar` 15.36% |
| 2 | `vm.platformScalar` 11.86% | `storage.Record.Clone` 12.25% |
| 3 | `storage.Record.Clone` 8.16% | `vm.queriedSObjectFieldsValue` 10.25% |
| 4 | `vm.queriedSObjectFieldsValue` 7.35% | `vm.putSystemFields` 5.90% |
| 5 | `dml.summaryNumericRat` 5.06% | `vm.(*VM).recordFromValue` 4.63% |

## Verification

The per-row comparison in `TestSummarySumMatchesRationalAfterEveryRow` matched on both revisions. It compares each row's acceptance, contribution count, result kind and exact decimal text with the rational implementation. Cases cover fixed and mixed scales, cancellation, both directions of integer overflow, scaled overflow, arbitrary precision, alternate numeric spellings and invalid inputs.

A separate exhaustive check compared every fast-path acceptance among 402,234 strings of up to five characters from a numeric syntax alphabet with `big.Rat.SetString`. All 3,920 accepted spellings agreed.

| Check | Result |
| --- | --- |
| `go test -p 2 -run NativeConformance` | Passed all 9 DML and 92 VM top-level tests. |
| `go test -p 2 ./internal/dml` | Passed. The opt-in fuzzy confidence dump also passed with its output path set. |
| `go test -p 2 -race ./internal/dml` | Passed all 834 top-level tests with the diagnostic dump enabled. The dump matched the regular build byte for byte. |
| `go test -p 2 -timeout=0 ./internal/vm` | 5,088 registered tests accounted for. 5,076 passed, four failed identically on the base, and eight require the legacy DataWeave installation. |
| `go test -p 2 -race -timeout=0 ./internal/vm` | 5,085 registered tests accounted for. 5,071 passed, six failed, and the same eight DataWeave cases required the optional toolchain. The detector emitted no race reports. |
| `go vet ./internal/dml ./internal/vm` and `gofmt -l` | Passed. |

The four regular VM failures reproduced individually on both revisions.

| VM guard | Observed on both revisions |
| --- | --- |
| `TestValueSizeGuard` | `vm.Value` occupies 320 bytes against the 312-byte budget. |
| `TestValueSameHeaderAndBackingGuardsValueFieldCount` | The struct has 49 fields against an expected 48. |
| `TestJSONParserDiskCachePayloadIdentity` | The parser cache produced the same unexpected payload digest on both revisions. |
| `TestValuePersistedCacheMatchesParent` | The value digest matched its fixture. The persisted cache digest differed from its fixture and matched across revisions. |

Race validation partitioned the VM tests using the race build's own registry. The longest shard was subdivided, including all 42 route, org-shape and caller subtests of `TestNamesOnlyGlobalDescribeMatchesCompletedSpread`. The completed test names matched the unsharded race registry. The four guards above reproduced on both race builds as well.

Two elapsed-time checks also failed in the race run. `TestCompositeAliasRemovalWorkBudget` exceeded two seconds in the shard, then passed in isolation on the base (1.70 s) and candidate (1.78 s). `TestBulkPrivateCaseShareBudget` exceeded its one-second budget in the shard (1.03 s) and on isolated race runs of both the base (1.19 s) and candidate (1.77 s). Both regular builds passed both checks.

The legacy DataWeave test helper requires an explicit toolchain installation. The cloud workspace lacked that installation, and a request to the repository for its pinned engine returned HTTP 403.

An additional `go test ./internal/repoguard` reported `TestNoCampaignTextInSourceAndTestdata` and later reached its default ten-minute timeout. The individual test reproduced on the exact base, where `internal/apextest/testdata/conformance/grid_h3_open/native-run.md` was already tracked.

The component change class is `performance`. The release-cut bump class is `testRuntimeCacheABI` under section 4 of `docs/WORKFLOW.md`. The standalone PR checker flags this deferred bump on the component branch.

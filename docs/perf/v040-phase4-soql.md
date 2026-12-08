# SOQL-heavy Apex performance on fold11

Storing group membership as input positions reduced median mixed-query time from **47.29 ms to 42.48 ms (−10.18%)** and bytes per transaction from **24.45 MiB to 15.11 MiB (−38.17%)**. Both benchstat comparisons used ten samples per revision and gave p < 0.001.

## Workload and method

The baseline is `3c74e07a3c6989cfce82093fc70da502ece953a5`. Both binaries used the same benchmark source, Go 1.27.4, CGO, linux/amd64, an AMD EPYC 9V74, and GOMAXPROCS=1. Codex (GPT-6) ran the comparisons locally.

`BenchmarkApexQueryMix` builds 10,000 Accounts and compiles one anonymous Apex program before timing. Each operation starts a VM, attaches the fixture, and executes four inline queries. An Id lookup returns one Account. Two unindexed equality predicates each match 2,500 Accounts, sort by Name and return the first 50. One also projects Parent.Name. The aggregate scans every Account and returns four ordered groups with 2,500 members each. The Apex assertions run inside the timed transaction.

An initial ten-sample, 800 ms baseline measured 58.53 ms/op. In a short interleaved comparison (32 transactions per process), mixed time was inconclusive (55.11 to 51.38 ms/op, p = 0.247). Allocated bytes fell 36.12% (p < 0.001). The confirmation pinned both binaries to one CPU and increased the sample length to 100 transactions, reducing the influence of first-use costs and host scheduling. Five A–B–B–A cycles gave ten fresh processes per revision for each benchmark. The existing `BenchmarkGroupByIdScan` ran for one second per sample and grouped 2,000 Contacts by two fields.

| Benchmark | Time/op, before → after | Bytes/op, before → after | Allocations/op, median |
| --- | --- | --- | --- |
| Mixed Apex | 47.29 → 42.48 ms (−10.18%) | 24.45 → 15.11 MiB (−38.17%) | 50,324 → 50,325 |
| GroupByIdScan | 5.099 → 4.024 ms (−21.09%) | 3.430 → 1.294 MiB (−62.27%) | 14,549 → 14,550 |

The retained change clears 3% on time and bytes for both benchmarks (all four p < 0.001). It saves bytes by shrinking group storage. Each benchmark used one more allocation per operation.

## Hotspots at the baseline

1. Appending full records to aggregate groups used 1.35 GiB of the 3.17 GiB allocation profile. A record can belong to multiple groups under ROLLUP or CUBE.
2. Reserving the matched-record slice for every candidate used 1.32 GiB. The same reservation serves sparse filters and dense results.
3. Predicate evaluation in `matchesWithScratch` used 14.52% of CPU samples inclusive (6.19% flat).

The change addresses the first hotspot. Each group appends integer positions in scan order. Consecutive positions identify an input slice directly. Interleaved positions gather into one query-local record buffer that the next group can reuse after aggregation finishes.

## Profile top five

Both profiles used `BenchmarkApexQueryMix` with a seven-second benchmark duration. The percentages are flat shares from `pprof -top` on CPU samples and `pprof -alloc_space -top` on allocated bytes. They include process and fixture setup. Each column has its own denominator.

| Rank | CPU before | CPU after | Allocated bytes before | Allocated bytes after |
| --- | --- | --- | --- | --- |
| 1 | soql.ExecuteWithCacheAndContext 9.09% | soql.ExecuteWithCacheAndContext 9.56% | soql.aggregateRecords 44.37% | soql.ExecuteWithCacheAndContext 67.82% |
| 2 | runtime.memclrNoHeapPointers 7.83% | soql.matchesWithScratch 7.67% | soql.ExecuteWithCacheAndContext 41.65% | slices.Grow (record buffer) 5.54% |
| 3 | soql.matchesWithScratch 6.19% | maps.(*Map).getWithoutKeySmallFastStr 6.19% | soql.candidateRecordIDs 1.74% | soql.aggregateRecords 4.97% |
| 4 | runtime.tryDeferToSpanScan 5.56% | runtime.scanObject 4.04% | vm.queriedSObjectFieldsValue 1.40% | vm.queriedSObjectFieldsValue 2.60% |
| 5 | maps.(*Map).getWithoutKeySmallFastStr 4.55% | runtime.tryDeferToSpanScan 4.04% | soql.asciiTextSortKeys 1.00% | soql.candidateRecordIDs 2.52% |

## Equivalence and validation

`TestRollupMembersAllocationBudget` first compares COUNT, MIN, MAX and SUM for two interleaved groups of unequal size and their grand total against independent scalar queries. It then measures a 2,000-record ROLLUP against a 4 MiB per-query budget. The combined test fails on the fold11 executor at about 8.1 MiB per query and passes with position-based group storage at about 2.1 MiB.

A separate Apex class ran the four workload queries on both revisions with tracing and coverage enabled. The JSON snapshots matched byte for byte across all ordered result rows, four debug lines and their events, governor counters (four queries and 105 charged rows), limit violations, 16 coverage events, and the error type and message from an invalid grouped query.

| Local check | Result |
| --- | --- |
| `go test -p 2 -count=1 ./internal/soql` | Passed |
| `go test -p 2 -count=1 -run NativeConformance ./internal/soql` | All six tests passed |
| `go vet -p 2 ./internal/soql` | Passed |
| `go test -race -p 2 -count=1 -timeout=0 ./internal/soql` | Passed |
| `gofmt -l` on the three changed Go files | Clean |
| Allocation and equivalence test from a clean source archive | Passed |

The repository assigns the `testRuntimeCacheABI` bump class to SOQL implementation changes. The local branch checker flags this pending bump, which the release cut owns. Its pattern scan passed with the private denylist unavailable. Its test-first warning reflects the single commit containing the optimization and its equivalence test.

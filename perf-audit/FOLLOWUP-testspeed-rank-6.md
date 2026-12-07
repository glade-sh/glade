# TESTSPEED rank 6 — semantic analysis after compile exclusions

Dropped the request-local body parse cache at base `9d77076758377cf45f1b860faf714e849daa2991`. It reused all 53 requested parses on A’s retry and all 3,134 on D’s. Neither whole suite established the required 5% speedup.

The base already preserves declarations and captured source when it filters the index. The experimental Go overlay retained each successful saved-body IR during one test request. A hit required the same file, normalized source bytes, body bytes, range and parser flags. Both passes ran syntax admission, name binding and diagnostic generation against their actual index. Failed parses followed the original path.

## Measurements

Go 1.27.4, linux/amd64, CGO enabled, `GOMAXPROCS=1`. Workload pins were `dd445c18f5399f050c675212c1be40f2aafe94df` (A) and `f5072b44781e7f31cb396c6919cfa7d0ead0ec6a` (D). Each CLI started in a fresh process with the same absolute project path, empty incoming duration history, coverage, JSON output, and `--no-serve --no-cache --no-progress`.

| Whole suite | Base wall | Trial wall | Base → trial sampled allocated bytes | Base → trial sampled allocations |
|---|---:|---:|---:|---:|
| A, 49 methods | 4.755 s | 4.667 s | 511.4 → 469.3 MB | 2.406 → 1.860 million |
| D, 3,999 methods | 373.037 s | 424.975 s | 14.423 → 14.196 GB | 148.720 → 142.847 million |

A’s wall times are medians of ten alternating pairs after warm-up (−1.9%, benchstat p = 0.684). D’s single unprofiled pair was 13.9% slower. Allocation estimates come from separate full-suite heap profiles. The profiled runs took 4.836 → 7.263 s on A and 479.144 → 578.493 s on D.

`BenchmarkCompileGateSemanticRetry` timed full analysis of 25 files and 97 method bodies, then analysis of 24 files and 96 bodies after excluding one invalid class. Each operation created its own cache. Ten alternating pairs in fresh processes, with 20 operations per sample and identical benchmark code, gave the following medians.

| Per two-pass operation | Base | Trial | Benchstat |
|---|---:|---:|---|
| Wall | 125.00 ms | 119.51 ms | −4.4%, p = 0.218 |
| Allocated bytes | 21.07 MiB | 20.38 MiB | −3.26%, p < 0.001 |
| Allocations | 104.7k | 103.6k | −1.00%, p < 0.001 |

The initial ten 500 ms samples per binary also showed no significant wall improvement (107.2 → 132.0 ms, p = 0.105). Iteration counts ranged from one to six, so fixed counts controlled the contribution of process initialization. In the separate focused CPU profiles, the base sampled 90 ms under `vm.CompileAnonymousWithOptions` on the reduced pass. The trial sampled none there.

| Full-suite CPU profile | Initial files / bodies | Retry files / bodies | Hits from prior pass | All retry CPU, base → trial | Retry CPU under `vm.CompileAnonymousWithOptions`, base → trial |
|---|---:|---:|---:|---:|---:|
| A | 7 / 115 | 5 / 53 | 53 | 0.41 → 0.51 s | 0.01 → 0.00 s |
| D | 982 / 12,806 | 257 / 3,134 | 3,134 | 4.75 → 5.13 s | 0.18 → 0.01 s |

Both binaries analyzed the same numbers of files and bodies. The counts cover files with method-body work items, including constructors and accessors. The profile labels include analysis workers. The entire base D run sampled 458.76 CPU seconds, of which the retry’s body parser accounted for 0.18 seconds.

## Equivalence

- `TestCompileGateSemanticRetryMatchesFull` passed at API 62.0 and 67.0. It compared complete semantic results and serialized bytes with fresh analysis after removing a referenced type, removing its caller, restoring the index, editing a same-length operand, and shifting source lines.
- `TestCompileGateSemanticRetryOrderedOutput` passed at both APIs. It exercised the recursive gate, three ordered exclusions, a surviving test, and coverage. The fresh and reuse paths returned identical report values and JSON after removing elapsed times.
- All ten measured A pairs, both initial unprofiled suite pairs, and the profiled A pair matched on exit status and complete ordered outcome bytes under the audit’s verified numeric `durationMs` deletion. A returned 1 with 23 passes, 26 compile errors and two excluded classes. D returned 100 with 825 passes, 14 failures, 3,160 compile errors and 756 excluded classes. A’s stderr matched exactly. D’s warnings matched byte for byte after removal of the logger timestamps.
- The profiled D pair **failed** the complete comparison. Four passing cases differed only in line coverage. Aggregate covered lines were 4,852 on the base and 4,857 on the trial. All flattened outcomes and ordered exclusions matched. The earlier audit describes the same five-line variation, but this experiment did not establish its cause on this base. Coverage remained in the comparison.
- A separate CLI replay exercised an invalid dependency chain and a surviving DML test. The full report, coverage and 16 trace events matched after excluding elapsed times at their verified paths. All 16 governor counters matched. Both raw debug messages and their structured events matched byte for byte, including positions 5 and 12.

| SHA-256 of ordered outcome bytes | Base | Trial |
|---|---|---|
| A | `0e713ccbe4e2e71afe64da861dddf831ef8ca749603d86969788d6ecc1ef3961` | Same |
| D, unprofiled | `8d0f7b5f8773fc9e4308f6fa67c39281d30b455528f856de4dfc3ec709b926db` | Same |
| D, profiled | `8d0f7b5f8773fc9e4308f6fa67c39281d30b455528f856de4dfc3ec709b926db` | `39f0adf40355cef34beaf34f3292a92f1c0cf2f074714d74c417ec6692a99041` |

## Independent replay on the pinned base

The unchanged base produced both D coverage totals in a second checkout. It covered 4,852 lines in an unprofiled run and 4,857 in a profiled run. The four differing cases all passed. The unprofiled trial also covered 4,852 lines. Its complete ordered outcome bytes matched the unprofiled base under the audit comparison, including all 756 exclusions and their diagnostics. The unprofiled wall times were 316.749 s on the base and 334.683 s on the trial. This reproduces the coverage variation on the base. Its cause remains unresolved.

A second focused benchmark, `BenchmarkRank6SemanticPasses`, analyzed A's actual full and reduced indexes. Ten alternating pairs gave 1.541 → 1.474 s (p = 0.247), 253.8 → 253.9 MiB (p = 0.529) and 1.656 → 1.653 million allocations (−0.17%, p < 0.001). The four-pass differential test `TestRank6ParseRebindEquivalence` also passed. A retained caller acquired the same diagnostic as fresh analysis when its referenced type disappeared.

## Verification

The only tracked change is this report. All trial code and tests used temporary Go overlays. `gofmt -l` listed no files, `go build -p 2 ./...` passed on the delivery tree, and `go vet -p 2` passed on both experimental packages (`internal/sema` and `internal/apextest`).

The ordinary trial run used `-p 2 -count=1 -timeout=0`. Both differential tests, `TestCompileGateOrgConformance` (60 native rows at both API versions), `TestSchemaReferenceGateFeatureNativeReceiverRoutes` and `TestSchemaReferenceGateRelationshipNativeBindingRoutes` passed. Both differential tests also passed with `-race -p 2 -count=1 -timeout=0`. No Go packages changed in the delivery tree.

`go test -p 2 ./internal/repoguard -count=1` failed `TestPublicCampaignData` and `TestPublicReleaseData`. A clean checkout of the pinned base reproduced all seven redacted findings byte for byte. None cited this report.

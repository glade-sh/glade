# Glade v0.40 performance phase 3

## Baseline

Base `4eac9c06be3afeb0cf2bcc523d78502c8d4f08a2` on
`origin/perf-v040-p2-startup`. Linux amd64, AMD EPYC 9V45, Go 1.27.4,
CGO enabled and `GOMAXPROCS=1`. Node 24.22.3 ran the locked LWC toolchain.
Profiles and benchmark comparisons ran serially.

| Workload | Selection |
| --- | --- |
| Apex test class | `BenchmarkPhase3ApexHeavy`, one `@isTest` class. Populate a list and map with 180 integer calculations, verify corresponding values, and assert the final sum. |
| Trigger and DML | `internal/vm.BenchmarkExecTriggerDML`, 25 Account inserts with a before-insert trigger. |
| SOQL scan | `internal/soql.BenchmarkParseAndExecute`, 1,000 unindexed Accounts, boolean predicate, ordered projection and limit of 50. |
| LWC bundle | Compile one API 67 bundle with 48 conditional template rows, 40 JavaScript getters and 40 stylesheet rules. Sample the Go driver and the Node child separately. |
| Cold CLI | Spawn a fresh standalone `glade version` process each time. Filesystem page cache had normal host behavior. |
| 1,000-test suite | `internal/apextest.BenchmarkRunTestSuite/methods=1000/setup=false`, 1,000 single-method test classes. |

The Go workload profiles use test binaries built by `go test -p 2 -c` at the
base. Run the selected benchmark with `-test.run '^$' -test.benchmem
-test.benchtime 5s -test.cpuprofile <cpu> -test.memprofile <mem>`.
The profiles include fixture setup, benchmark calibration and Go allocation
sampling. Read memory profiles with `pprof -alloc_space`. Percentages describe
each workload's profile. CPU and allocation percentages are inclusive unless
specified, so callers can overlap.

The LWC Go parent spends much of its wall time waiting for the Node compiler.
The Node child CPU and allocation shares use V8 profiles converted to pprof
with matching call stacks. The Node byte sample includes objects collected
during the run. Go `B/op` and `allocs/op` measure the driver only.

Cold CLI CPU sampling starts in an early package initializer in a profiling
build of the standalone command. Merge 30 fresh-process CPU profiles and 10
fresh-process allocation profiles, then cross-check startup coverage with
`GODEBUG=inittrace=1` on the uninstrumented binary. The sampler and allocations
from earlier dependency initialization have different coverage. Cold CLI
benchmark timings come from the uninstrumented executable.

| Workload | Time/op | B/op | Allocations/op |
| --- | ---: | ---: | ---: |
| Apex test class | 48.29 ms | 11,924,214 | 53,297 |
| Trigger and DML | 4.14 ms | 2,067,683 | 16,324 |
| SOQL scan | 1.00 ms | 539,698 | 251 |
| LWC bundle | 296.74 ms | 135,659 | 441 |
| Cold CLI subprocess | 7.07 ms | 11,688 | 35 |
| 1,000-test suite | 560.24 ms | 244,175,681 | 874,548 |

The rows are one baseline benchmark run per workload. The cold CLI allocation
columns describe the Go parent process's subprocess launch. The cold child
allocation profile separately covers the command and package initialization.

## Ranked hotspots

Ranked by measured share, the amount of work a fix could remove, and
conformance risk. Expected wins are estimates for the named workload.

| Rank | File and function | Profile | CPU | Alloc bytes | Proposed fix, expected win and conformance risk |
| ---: | --- | --- | ---: | ---: | --- |
| 1 | `internal/sema/sema.go:(*Analyzer).exportKnownTypes` | Apex | 10.27% | 17.94% | Project the independently owned output map directly. Expect 4–7% Apex time. Low risk. Verify canonical key uniqueness and exact exported spelling and values. |
| 2 | `internal/sema/sema.go:(*Analyzer).addKnown` | Apex | 7.40% | 18.89% | Size the known-type map for the platform view before insertion. Expect 3–6% Apex time and 5–12% bytes. Low risk. Preserve every insertion and the workspace, alias and platform precedence. |
| 3 | `internal/storage/standard_fields.go:enrichStandardFieldsFromV2Describe` | Trigger/DML | 4.66% | 11.11% | Index capture positions, convert only matching fields and skip unused picklist conversion. Expect 2–4% trigger time and 5–9% bytes. Low risk. Preserve alias resolution, picklist ownership and explicit overrides. |
| 4 | `internal/sema/body_ir.go:(*Analyzer).checkBodyText` | 1,000 tests | 14.60% | 6.36% | Reuse body scans across text checks that consume identical tokens and offsets. Expect 2–4% suite time. Medium risk. Keep fallback parsing and diagnostic position and precedence. |
| 5 | `third_party/lwc/compile.mjs:loadCompiler` | LWC Node | 33.26% | 33.21% | Explore compiler-process reuse across repeat preview requests with the same toolchain generation. Expect 15–25% warm preview time. High risk. Preserve project isolation, version, environment and failure behavior. |
| 6 | `internal/vm/trigger_runtime.go:triggerContext` | Trigger/DML | 3.81% | 8.00% | Defer backing map population for contexts where the corresponding map is hidden, keeping reference allocation order. Expect 1–2% trigger time and 2–4% bytes. Medium risk. Preserve map/list aliases, Id keys and trigger retry behavior. |
| 7 | `third_party/lwc/compile.mjs:transformTemplate` | LWC Node | 8.05% | 10.50% | Reuse a successful transform within one compile when filename, source and all compiler options match. Expect up to 5% on projects that share templates. Medium risk. Keep source ranges, stylesheet import rewrites and diagnostics. |
| 8 | `third_party/lwc/compile.mjs:transformJavaScript` | LWC Node | 7.80% | 5.02% | Assess whether the pinned transform can consume preflight's parse without rebuilding it. Expect 2–4% LWC time. High risk. Babel parser options and decorator rules differ across passes. |
| 9 | `internal/sema/body_ir.go:(*Analyzer).checkIRCall` | 1,000 tests | 6.84% | 1.76% | Reuse receiver-path and scope lookups within one expression check. Expect 1–2% suite time. Medium risk. Verify reported diagnostics, shadowing and overload precedence. |
| 10 | `third_party/lwc/compile.mjs:walkAST` | LWC Node | 0.54% | 3.10% | Traverse enumerable own children without materializing `Object.values` arrays. Expect up to 2% of Node bytes. Medium risk. Preserve visitation order and parser metadata handling. |

The SOQL scan was dominated by the in-flight executor work. Record value
lookup accounted for 47.17% of sampled CPU, and the executor accounted for
68.03% of flat allocation bytes. Cold start had nine CPU ticks across thirty
processes. The strongest cold signals were regular-expression compilation
(55.56% CPU, 33.67% allocation bytes) and storage initialization
(11.11% CPU, 46.70% allocation bytes). The init trace confirmed storage
initialization as a large early allocation source. The suite's largest
allocation site was the in-flight static heap root build at 45.81% flat.

## Prototype results

Benchstat medians from ten base/head pairs per benchmark. Every pair used the
same benchmark source against the base and the isolated prototype. Pair order
alternated between base first and head first. The warmed export guards and
the other two trials used a fixed CPU.

| Prototype | Time/op | B/op | Allocations/op | Result |
| --- | ---: | ---: | ---: | --- |
| `BenchmarkExportKnownTypes` | 5.717 → 2.046 ms (−64.21%) | 2,663,728 → 2,360,624 (−11.38%) | 67 → 66 (−1.49%) | Kept in `d92805c23`. |
| `BenchmarkPrepareAnalysisModel` | 3.039 → 3.182 ms (+4.71%, p=0.579) | 4,017,184 → 4,017,184 | 11,187 → 11,187 | Dropped. The target showed no reliable time gain and identical allocation metrics. |
| `BenchmarkEnrichStandardFieldsFromV2Describe` | 133.13 → 29.03 µs (−78.19%) | 246,658 → 14,976 (−93.93%) | 1,406 → 114 (−91.89%) | Kept in `45c1926f5`. |

- **Type export.** Repeated the two noisy guards after warm-up. Apex improved
  from 69.85 to 56.31 ms/op (−19.40%) and method-body checking showed no
  regression. The 200- and 2,000-type analyzer benchmarks and 1,000-test
  suite cleared the guard. Sorted-projection equivalence, focused sema
  tests and all 53 sema NativeConformance tests passed.
- **Known-type map presizing.** Fresh and reused analyzers agreed on exported
  types and precedence. Focused sema tests and all 53 sema NativeConformance
  tests passed. The timing estimate on the Apex guard also moved beyond 2%
  in the adverse direction with wide variance.
- **Describe enrichment.** Trigger/DML time was 3.879 → 3.851 ms/op
  (−0.73%), allocated bytes fell 11.26%, and allocations fell 4.92%.
  The storage, SOQL, Apex and suite guard medians cleared the 2% limit.
  Eager-projection equivalence, focused storage tests and all four storage
  NativeConformance tests passed.

Each isolated prototype passed `go vet -p 2` for its package. The retained
changes include direct benchmarks for both changed hot paths.

The combined branch passed `go test -p 2` for 11 focused tests and 57
top-level NativeConformance tests in sema and storage. Both direct
benchmarks passed a `go test -bench` smoke run. Package vet, gofmt and the
final diff check passed.

## Ranks 4–6 trials

The trials used approved base `fd9fb34f81`, Go 1.27.4, CGO and
`GOMAXPROCS=1` on Linux amd64. Each isolated Go candidate and its base ran
six 5-second samples on the same fixed CPU for benchstat. The existing
1,000-test and trigger/DML benchmarks were unchanged.

| Rank | Trial | Benchstat | Decision |
| --- | --- | --- | --- |
| 4 | Share the ignored-text index, assignment spans and local declaration matches across checks. Preserve fallback parsing and diagnostic ordering. | Suite median 748.3 → 695.5 ms/op (−7.1%, p=0.394). Six alternating confirmation pairs gave 730.4 → 701.0 ms/op (−4.0%, p=0.589). Neither comparison resolved a time or allocation change. The warm 2,000-class method-body guard saved 0.93% bytes and 1.32% allocations, with no detected time change. | Dropped because the suite did not establish a repeatable 3% runtime gain. |
| 5 | Evaluate retaining Node compiler processes across compile requests. | The reconstructed API 67 bundle with 48 conditional rows, 40 getters and 40 stylesheet rules took 537.1 ms/op at baseline over six samples with Node 24.22.3. There is no candidate delta. | Dropped on conformance grounds. A fresh child per request is observable through Node preload hooks and is covered by `TestLWCCompilerSingleProcessPerRequest`. Ordinary preview requests already use the compiled manifest cache. |
| 6 | Skip hidden trigger maps and Id keys while reserving their reference slots. Use the context as the trigger frame and preserve visible list/map aliases. | Trigger/DML median 5.229 → 5.247 ms/op (+0.34%, p=0.818). Bytes fell 7.34% and allocations fell 3.70% (both p=0.002). | Dropped because runtime gain was below 3%. |

The rank 4 candidate passed the full sema suite, including 53 top-level
NativeConformance tests, and five focused Apex runner checks for parser
ranges, semantic diagnostic routing and fallback body handling. The
repository uses shards for broader Apex runner coverage. The sema suite's
existing Iterable diagnostic test reported two capture-gap subtest skips.

The rank 5 baseline passed the per-request process contract and all 11 local
LWC NativeConformance tests with Chromium enabled.

The rank 6 candidate completed the full VM suite with 5,006 top-level
passes, including all 81 top-level NativeConformance tests. The trigger map
visibility, equivalent Id and partial retry checks passed. Eight DataWeave
tests self-skipped because the local toolchain was unavailable. The existing
SOQL safe-navigation bind replay excluded two subcases.

The follow-up retained rank 6 for its reduction in allocation work. On the
trigger-only tree, the median was 4.511 → 4.351 ms/op (p=0.310), with 7.34%
fewer bytes/op and 3.70% fewer allocations/op (p=0.002 for both allocation
metrics). All 81 VM NativeConformance tests and the Apex trigger replay passed
on that tree.

# Apex test performance audit

The final comparison uses pinned base `90169b7e16a90d75becb907250a8f8d1fc0f95ea` and storage implementation `73ec2319dd8846996b6e016949a57ecc4d30781c`. The CLI binaries were built from clean trees with Go 1.27.4 on Linux amd64, CGO enabled. All final measurements ran serially with `GOMAXPROCS=1`.

## Final cold CLI measurements

Workload A ran with coverage enabled in a fresh process using `--no-serve --no-cache --json --no-progress` and a fresh empty duration history. Each binary used the same absolute project checkout. The table gives median elapsed time over ten pairs after one warm-up per binary and selection. Binary order alternated within each selection. Timing excludes builds and includes process startup through exit.

| Workload A selection | Pinned base | Final | Elapsed reduction |
|---|---:|---:|---:|
| Full suite (49 methods) | 2.446 s | 2.096 s | 14.3% |
| A-C002.M001 | 2.684 s | 2.210 s | 17.7% |

## Final storage measurements

The lookup scans the existing fields directly for ordinary names until it has confirmed three misses in the catalog pass. The next ordinary lookup without an exact hit builds the stack bitset. Possible matches still consult the live resolver. Implicit Id and names containing `__` retain their namespace and virtual-field handling.

| Fresh PermissionSet enrichment | Pinned base | Final |
|---|---:|---:|
| Elapsed | 24.055 ms | 4.978 ms |
| Allocated bytes | 561,713 B/op | 561,712 B/op |
| Allocations | 12,637 allocs/op | 12,637 allocs/op |

Each column is the median of ten samples of `BenchmarkEnsureStandardPermissionSetFields` with the identical benchmark compiled into both binaries. Each sample ran in a fresh process with `-test.benchtime=500ms -test.benchmem`. Binary order alternated by pair.

| Exactly two missing checkboxes | Pinned base | Final | Final allocation |
|---|---:|---:|---:|
| Repair | 81.8 µs | 55.5 µs | 0 B/op, 0 allocs/op |
| Enrich | 129.0 µs | 92.3 µs | 0 B/op, 0 allocs/op |

For this comparison, the test binary included the pinned base’s two checkbox functions under distinct names via a test-only Go overlay. Both implementations processed the same warmed fixture shape. Each median uses five 500 ms samples with alternating order. The checked-in benchmark covers two and four omissions. The elapsed-time regression test compares each two-miss route to a complete pass plus two direct resolver scans on the same machine. Both route assertions failed when replayed on reviewed tip `fbb42ff43` and passed on the final implementation.

## Final ordered outcome comparison

The initial comparison ran each workload once per binary in each of two configurations. The cold runs used coverage, phase counters, disabled caches and an explicit empty duration history. The default-cache runs started with empty project and user caches, coverage off and default history. Each row gives the common exit code and SHA-256 of matching ordered reports after removing only the numeric elapsed-time properties using the comparison below. The reports include every selected outcome, diagnostic, and coverage row. Absolute checkout paths are part of the report bytes.

| Workload | Methods | Exit, cold / default | Cold with coverage (SHA-256) | Default cache (SHA-256) |
|---|---:|---:|---|---|
| Workload A | 49 | 1 / 1 | `9d55684c33d2219e85bcc1d120f13afa50c0878eb055b501ce5a5760ae1d3683` | `39912d936631bc74db924a9c9b7b64de08685e018cb961597b53d0b3421437c2` |
| Workload B | 322 | 100 / 100 | `590ae24ef124a43e5c60f57e991dd57bfbe8b03a56039daee14085d1af1386a8` | `a3a1d070bb205527424ff22de81e51230678c2b25fbba15cf4f698323e438830` |
| Workload C | 484 | 0 / 0 | `4f8f00125ff368556447720d786b5e4cc4eacee6152b6fd695246004748594e7` | `0eb63da77daf7bbb162625f44a420fdd329905f84f60c4228564d90393497a5f` |
| Workload D | 3,999 | 100 / 100 | See replay below | `4321cdb21b71429312ef65ed7f86cb46f81632097a8ff4c25458dafc7516e7b3` |
| Arithmetic | 1,000 | 0 / 0 | `e32385cad61a16bba98c372822a9f540655458b2f4a27b7c11910a6ae2d44c8c` | `ea673d32aa19ad4a51b6ac8c7c807f5dff1d6b142abe4d9ca520275ee4e40f0a` |
| Arithmetic with setup | 1,000 | 0 / 0 | `d3751dbda5b6b4f7f88f33ab88abdb6f259ae5810f44d49f668c3de8ad794c47` | `4c6cca894a7b38213976b0ba12d280a7c1852216be227a67431839e22431bcf5` |
| Describe | 761 | 0 / 0 | `3bead7211b102bf21802f6b4f72574907b9afe558656cecc66cf21b38259b867` | `a9d16b3978ac903dc1b9fccee1d47bde2f82a77f50362ee46e08ab4fd8fe45d2` |

The next table gives full-suite wall time in seconds for those initial pairs. The repeated Workload A measurements above quantify its cold-run change.

| Workload | Cold base | Cold final | Default-cache base | Default-cache final |
|---|---:|---:|---:|---:|
| Workload A | 3.026 | 2.187 | 3.091 | 2.361 |
| Workload B | 135.448 | 136.013 | 138.598 | 136.367 |
| Workload C | 13.053 | 12.232 | 12.667 | 11.727 |
| Workload D | 268.532 | 267.949 | 271.095 | 262.946 |
| Arithmetic | 1.511 | 1.664 | 2.063 | 1.825 |
| Arithmetic with setup | 2.786 | 2.968 | 3.159 | 3.205 |
| Describe | 60.321 | 57.539 | 56.244 | 53.920 |

All 14 initial pairs matched on exit status and stderr after removing WARN timestamps. Thirteen pairs had identical duration-stripped reports. Workload D emitted the same ordered warnings with different logger timestamps. The repeated Workload A pairs matched on every run.

Workload D's first cold pair returned identical ordered test outcomes. Four passing methods differed in which overload received line coverage, changing the suite total by five lines. A fresh process can register tied methods in Go map iteration order. The runtime accepts both Id and String map keys in this call and the two overloads share the same source file. The tie-breaking and registration code is present in the pinned base (`internal/vm/construct_runtime.go`, `internal/vm/method.go` and `internal/vm/type_coercion.go`).

| Workload D cold report SHA-256 | Base run | Final run |
|---|---:|---:|
| `59673a9085d01332fdf5349973e5dd2d9332b68793cd85920a2b77cd9438537b` | 1 | 2 |
| `048991ce88686f483fd3c6eb9dc27772769a40e4dda6b67404a43984a293333f` | 2 | 1 |

The pinned base reproduced every duration-stripped cold report observed with the final binary, including all coverage bytes.

## Final regression checks

The final tree passed 54 focused storage tests, five DML tests, five REST tests and four additional VM and Apex runner conformance tests. The storage package passed vet, and gofmt reported no changes.

Replaying the sparse-scan and lookup-index tests with the pinned base resolver restored both failures. Replaying the four-miss allocation test with the intermediate folded map at `4c2fdf19d` allocated 737 times per operation on both paths. The final tree passed the sparse-scan and index checks and allocated zero times on both four-miss paths.

## Earlier folded-map audit

The following tables, profiles and compressed timing CSV compare base revision `90169b7e16a90d75becb907250a8f8d1fc0f95ea` with candidate `8562ec0a9caad985c64c731201b56daf6c42933f`. Linux amd64, Go 1.27.4, CGO enabled. The host exposed five logical CPUs and a four-CPU cgroup quota. The local one-shot CLI selected four workers. These results cover public projects as checked in, including their compile exclusions, runtime failures and unsupported methods.

[Measured speedup](#what-changed) · [Default CLI timings](#default-cache-cli-and-fixture-controls) · [Ranked opportunities](#ranked-opportunities) · [Per-workload timings](#workload-measurements) · [Profiles](#cpu-allocation-and-waiting-profiles) · [Verification](#verification)

### Inputs and comparison

Each of the four external projects ran at a pinned revision. The report and timing CSV use the same workload IDs. Within each workload, a class ID follows discovery order. Method IDs follow discovery order within their class. Generated fixtures retain their original names.

| Workload | Selected methods |
|---|---:|
| Workload A | 49 |
| Workload B | 322 |
| Workload C | 484 |
| Workload D | 3,999 |

The arithmetic workloads come from `writeBenchmarkApexTestProject` in `internal/apextest/runner_benchmark_test.go` with 1,000 methods and setup disabled or enabled. The describe workload comes from `BenchmarkDescribeCloneSuite` in `internal/apextest/describe_suite_benchmark_test.go` with 761 methods. The CLI ran on the generated projects. The storage fixture exercises an independent SQLite save and reload of 5,000 records.

Build each revision with `go build -o "$BINARY" ./cmd/glade`. Use the same absolute project checkout and output format for each binary. The timed command below runs from a fresh process, disables persistent cache reads and writes, and records coverage and phase counters. For the final comparisons, an explicit history file containing `{}` fixes the incoming class and method cost hints across binaries. A monotonic clock around process creation and exit supplies wall time. Process CPU, sum of concurrent method durations and wall time have different units of accounting. The profiler runs are separate from the comparison runs.

```sh
"$BINARY" test --project "$PROJECT" --no-serve --no-cache --json --no-progress \
  --code-coverage --duration-history "$EMPTY_HISTORY" --perf-json "$RUN/perf.json" >"$RUN/report.json" 2>"$RUN/stderr"
```

The equivalence check compares the process exit status and the bytes of the ordered JSON reports after deleting only numeric `durationMs` properties on the CLI summary, flattened cases, run, run summary, suites and suite cases. The comparison checks the number of removed properties and parses the result to prove the deletion was confined to those locations. All other bytes remain in the comparison, including every failure message, stack, status, selected file and line of coverage. For diagnostics on stderr the check records raw equality as well as equality after removing the Go logger's timestamp at the beginning of WARN lines. Warnings stay in emission order.

### What changed

The base scanned the definition’s existing fields for each missing catalog name. The candidate measured in this earlier audit cached folded field names in a map.

In the small public project, `ResolveFieldName` accounted for 0.64 of 2.61 sampled CPU seconds. Writing the feature-dependent flags of standard objects, removing disabled fields and merging standard fields all reached that resolver. This cost was paid during cold schema preparation and could also occur during a method's first access to lazy standard metadata.

| Workload A measurement | Base median | Candidate median | Benchstat, 10 samples per binary |
|---|---:|---:|---|
| Full suite, cold, coverage on | 1.977 s | 1.547 s | **21.78% faster**, p < 0.001 |
| One selected method, cold, coverage on | 1.844 s | 1.569 s | **14.89% faster**, p < 0.001 |
| Full suite, warm, coverage on | 1.459 s | 1.359 s | p = 0.165 |
| Full suite, warm, coverage off | 1.399 s | 1.328 s | p = 0.315 |

The single-method selection was `A-C002.M001`. Its wall time includes compiling the project and running the method. Both revisions returned the same existing project-level exclusion status. The repeated wall comparisons used separate checkouts of the same pinned source, one warm-up per binary, an explicit empty duration history and alternating binary order. The cold rows used `--no-cache`. The warm rows allowed the CLI to read and write its caches. These measurements used the ordinary CLI without phase counters or pprof. The coverage row with one instrumented process per revision appears separately in the seven-workload table.

Workload B and the describe fixture spent 142.48 and 74.22 CPU seconds respectively re-walking reachable values to account for the Apex heap. Workload D spent 183.36 CPU seconds under interpreted `while` loops. Two Workload D performance-logger classes repeatedly read the deterministic clock inside a busy loop and reached their existing governor exceptions. The heap traversal prototypes failed the performance gate. The catalog change leaves the scheduler, interpreter and governor accounting paths intact.

The full method and class timings include 7,615 selected methods and 2,496 classes in discovery order. A class row sums the measured durations of its methods. [Complete timing data in compressed CSV](testspeed-timings.csv.gz)

### Focused benchmark

Implementation commit `8562ec0a9caad985c64c731201b56daf6c42933f` changes the storage package. `BenchmarkEnsureStandardPermissionSetFields` constructs a fresh PermissionSet definition with one configured source field. It warms the catalog before timing, clones the same input for each iteration and calls the normal exported enrichment entry point. A bare PermissionSet can use the process-wide completed definition cache, so it would measure a different operation.

| Per enrichment | Pinned base | Candidate | Benchstat delta |
|---|---:|---:|---:|
| Wall time | 23.180 ms | 4.917 ms | −78.79% |
| Allocated bytes | 548.5 KiB | 959.9 KiB | +75.00% |
| Allocations | 12.64k | 18.13k | +43.49% |

All three comparisons have ten samples per binary and p < 0.001. The measured candidate allocated folded keys and maps within each catalog pass. `TestStandardFieldLookupMatchesFieldResolution` covers exact and folded hits, Unicode case folding, a case collision, implicit Id, namespace resolution, virtual location components, insertion and deletion.

For reproduction, check out the pinned base and the implementation commit into separate worktrees. Copy `internal/storage/standard_field_enrichment_benchmark_test.go` from the implementation worktree into the same location in the disposable base worktree so both binaries have the identical benchmark. In each worktree, build with `go test -c -o "$BINARY" ./internal/storage`. Run from the worktree's `internal/storage` directory.

```sh
GOMAXPROCS=1 "$BINARY" -test.run '^$' -test.bench '^BenchmarkEnsureStandardPermissionSetFields$' \
  -test.benchtime 500ms -test.benchmem -test.count 1
```

Run each binary once per pair for ten pairs, reversing the binary order on alternate pairs. Append the output for each binary to its own file and run `benchstat base.bench candidate.bench`. The recorded comparison used a Go build overlay for the original implementation and the same benchmark on both sides. Go 1.27.4 and benchstat revision `4febdb082b2c` were used throughout.

### Default-cache CLI and fixture controls

Each cell in the next table is one wall-clock measurement in seconds. Each binary ran on the same project path with an empty project cache and a separate user cache. This ran the CLI with coverage off, its default cache policy and no phase counters. Order alternated by workload. Both runs used `test --project "$PROJECT" --json --no-progress --no-serve`.

| Workload | Base wall (s) | Candidate wall (s) | Exit codes |
|---|---:|---:|---|
| Workload A | 2.436 | 2.290 | 1 / 1 |
| Workload B | 90.931 | 88.978 | 100 / 100 |
| Workload C | 5.818 | 5.269 | 0 / 0 |
| Workload D | 129.013 | 125.608 | 100 / 100 |
| Arithmetic | 1.692 | 1.373 | 0 / 0 |
| Arithmetic with setup | 2.139 | 1.688 | 0 / 0 |
| Describe | 15.749 | 15.543 | 0 / 0 |

The supplementary Go benchmarks use one timed iteration per subbenchmark. Each benchmark command starts a fresh process. The suite benchmark builds the test index before starting its timer. The SQLite benchmark includes fixture import, save, reload and the 5,000-row assertion.

| Benchmark | Base (s/op) | Candidate (s/op) |
|---|---:|---:|
| `BenchmarkRunTestSuite/methods=1000/setup=false` | 1.512 | 1.105 |
| `BenchmarkRunTestSuite/methods=1000/setup=true` | 1.398 | 1.531 |
| `BenchmarkDescribeCloneSuite` | 29.884 | 27.255 |
| `BenchmarkFixtureSeedAndExport` | 0.065 | 0.068 |
| `BenchmarkSQLiteStoreSaveAndLoadLargeFixture` | 0.054 | 0.054 |

The stock package uses its normal per-process Go worker default unless the environment supplies GOMAXPROCS. Its TestMain disables the runtime disk cache, leaves the in-memory runtime cache enabled and leaves the worker setting alone. With the shard selector unset the selection helper has no effect. The external benchmark harness calls the exported test-only disk cache switch and leaves the Go worker setting alone. Its two benchmark invocations each start a fresh process.

Run the original repository benchmarks at each compared revision with the same GOMAXPROCS value as the measurements. Both commands run only the named benchmark and retain its assertion on every expected pass.

```sh
go test -p 1 -run '^$' -bench '^BenchmarkRunTestSuite$/^methods=1000$/^setup=(true|false)$' -benchtime 1x -benchmem -count 1 ./internal/apextest
go test -p 1 -run '^$' -bench '^BenchmarkDescribeCloneSuite$' -benchtime 1x -benchmem -count 1 ./internal/apextest
```

```sh
go test -run '^$' -bench '^Benchmark(SQLiteStoreSaveAndLoadLargeFixture|FixtureSeedAndExport)$' -count=1 -benchtime=1x -benchmem ./internal/storage
```

#### Reproduce the three CLI fixture projects

Run this from the Glade repository root with Go 1.27.4 and Python 3. It extracts the generators at the measured base revision. Each of the `math` and `setup` directories contains 1,000 single-method test classes. The `describe` directory contains 49 test classes with 761 methods and 85 helpers.

```sh
fixture_root=$(mktemp -d)
python3 - "$fixture_root" <<'PY'
import subprocess
import sys
from pathlib import Path

base = "90169b7e16a90d75becb907250a8f8d1fc0f95ea"
def source(file):
    return subprocess.check_output(
        ["git", "show", f"{base}:internal/apextest/{file}"], text=True)

suite = source("runner_benchmark_test.go")
describe = source("describe_suite_benchmark_test.go")
writer = suite.split("func writeBenchmarkTestFile", 1)[1]
math = suite.split("func writeBenchmarkApexTestProject", 1)[1].split("func benchmarkLoadTestIndex", 1)[0]
desc = describe.split("root := b.TempDir()", 1)[1].split("index := benchmarkLoadTestIndex", 1)[0]
program = '''package main
import ("fmt"; "os"; "path/filepath"; "strings")
func main() {
    if err := os.Chdir(os.Args[1]); err != nil { panic(err) }
    writeBenchmarkApexTestProject("math", 1000, false)
    writeBenchmarkApexTestProject("setup", 1000, true)
    writeDescribe("describe")
}
'''
program += "func writeBenchmarkTestFile" + writer + "\nfunc writeBenchmarkApexTestProject" + math
program += "\nfunc writeDescribe(root string) {" + desc + "}\n"
program = program.replace("b *testing.B, ", "").replace("b.Helper()", "")
program = program.replace("b.Fatal(err)", "panic(err)").replace("writeBenchmarkTestFile(b,", "writeBenchmarkTestFile(")
(Path(sys.argv[1]) / "gen.go").write_text(program)
PY
go run "$fixture_root/gen.go" "$fixture_root"
```

Use `"$fixture_root/math"`, `"$fixture_root/setup"` or `"$fixture_root/describe"` for `--project` in the CLI measurement command.

### Execution and isolation

The default one-shot runner enables method parallelism. A positive `--parallelism` sets a requested budget. The effective number of owners is limited by `GOMAXPROCS`. On this host all seven base reports show four workers. A class dispatcher assigns work under a mutex. History can reserve more workers for a costly class. Additional workers can take methods from the same class as other classes finish. Each method writes a distinct result slot, and suite assembly uses selection order after join. The scheduler does not use the Apex `isParallel` annotation to select workers. See `internal/gladecli/test_command.go:169`, `internal/apextest/runner.go:2975`, `:3283`, `:3350`, `:3725` and `internal/apextest/dispatcher.go:113`.

Salesforce supports asynchronous parallel class execution. Its org setting can disable parallel Apex testing, and `@IsTest(isParallel=true)` explicitly opts a class into parallel execution even then, subject to additional restrictions. `SeeAllData` changes the visibility of existing records. Method writes are rolled back. Each test method sees the original setup data, even if another method changed or deleted it. Class setup and `SeeAllData=true` have documented compatibility restrictions. [IsTest](https://developer.salesforce.com/docs/platform/apex-dev/references/apex-dev/apex-classes-annotation-istest.html) · [Test data](https://developer.salesforce.com/docs/platform/apex-dev/references/apex-dev/apex-testing-data.html) · [Test setup](https://developer.salesforce.com/docs/platform/apex-dev/references/apex-dev/apex-classes-annotation-testsetup.html)

Glade takes a private run-level org from the compiled template. It loads permissions and primes metadata before class registration and freezing. A setup runs once per class and source file. Its private VM drains asynchronous setup work and captures limits, coverage and the deterministic random position. Each method receives a fresh VM and gets its own statics on access. The test's `SeeAllData` flag is set on this VM. The journal path gives each worker an isolated org, reuses it across eligible methods, then restores mutated rows, sequence counters, indexes and timestamp allocation. Other methods clone the org. Compiled definitions and immutable schema can be shared. See `internal/apextest/runner.go:732`, `:3262`, `:3916`, `:4042`, `internal/apextest/worker_org_reuse.go:28` and `internal/storage/isolation_journal.go:145`.

The local method transaction operates in memory. The largest observed mutex waits include 6.02 cumulative goroutine seconds building the shared standard-spread template on Workload B and 1.50 seconds at the platform type view cache on Workload C. On the setup fixture, the class dispatcher accounted for about 0.02 seconds of cumulative mutex wait. Worker joins account for much of the block profile. The separate save/load benchmark measures SQLite IO. The CLI CPU profiles recorded no samples in the SQLite paths. Startup, source loading and coverage report serialization still do filesystem IO.

The runner compiles selected test methods and setups in batches. Compile errors can cause a second semantic analysis of the reduced index. The clean 1,000-class arithmetic fixture separates startup and registration from a sub-millisecond method body. Its setup variant also measures the work of a class-level insert. The phase means below use observed counts, so they describe these projects and settings. They do not imply a universal constant for test overhead.

### Ranked opportunities

The ranking weighs measured cost, the number of affected workloads and the difficulty of proving Salesforce equivalence. Locations refer to the pinned base. For each row, the matching suite profile measures the CPU time on the call path named in the evidence column. The second table gives the per-workload budgets. Ranks 1, 3 and 4 overlap, and schema resolution can also appear under DML or relationship materialization.

| Rank | Area | Source | Effort | Alignment risk | Profile command |
|---:|---|---|:---:|---|---|
| 1 | Exact heap walk | `internal/vm/heap_model.go:385` | S | Low | `cpu 'approxHeapContainer'` |
| 2 | Catalog field misses | `internal/storage/standard_fields.go:2678` | S | Low | `cpu 'ResolveFieldName'` |
| 3 | Unchanged static graphs in strict heap checks | `internal/vm/control_flow.go:410` | L | High | `cpu 'staticHeapContainerSize'` |
| 4 | Enhanced-for collection reads | `internal/vm/heap_strict_cache.go:845` | M | High | `cpu_in 'executeForEach' 'heapSizeAndArm'` |
| 5 | Polling in Apex loops | `internal/vm/control_flow.go:1207` | L | High | `cpu 'executeWhile'` |
| 6 | Semantic analysis after compile exclusions | `internal/apextest/compile_gate.go:263` | L | High | `cpu_in 'runWithCompileGate' 'AnalyzeWithOptions'` |
| 7 | Virtual schema tables | `internal/soql/soql.go:898` | M | High | `cpu 'hydrateVirtualSchemaTables'` |
| 8 | Visualforce registry compilation | `internal/apextest/runner.go:4575` | L | High | `cpu 'collectVisualforcePageNames'` |
| 9 | Relationship misses that materialize standard objects | `internal/vm/lookup_assign.go:2775` | M | Medium | `cpu 'MaterializeStandardObjectSpread'` |
| 10 | Org copy at class setup | `internal/apextest/runner.go:4251` | L | High | `cpu 'cloneRuntimeOrgForClass'` |

Run the command against a suite CPU profile from the reproduction procedure. Use the matching binary for source attribution.

```sh
cpu() { go tool pprof -top -cum -show "$1" "$PROFILE_BINARY" "$CPU_PROFILE"; }
cpu_in() { go tool pprof -top -cum -focus "$1" -show "$2" "$PROFILE_BINARY" "$CPU_PROFILE"; }
```

Each number below is sampled CPU time on the named call path. The proposed change can affect only an eligible subset of that work. Available wall-time savings depend on worker overlap, GC and whether that work sits on the slowest class. A zero means no sample at 100 Hz. The before/after tables give the realized wall changes for measured implementations.

| Rank | Workload A | Workload B | Workload C | Workload D | Arithmetic | Arithmetic + setup | Describe |
|---:|---:|---:|---:|---:|---:|---:|---:|
| 1 | 0.00 | 140.12 | 1.62 | 49.00 | 0.00 | 0.00 | 73.26 |
| 2 | 0.64 | 1.48 | 0.56 | 1.43 | 0.15 | 0.20 | 0.20 |
| 3 | 0.00 | 0.15 | 0.28 | 38.24 | 0.00 | 0.00 | 70.37 |
| 4 | 0.00 | 99.56 | 0.35 | 38.03 | 0.00 | 0.00 | 59.64 |
| 5 | 0.00 | 0.03 | 0.38 | 183.36 | 0.00 | 0.00 | 0.00 |
| 6 | 0.18 | 0.00 | 0.00 | 6.68 | 0.00 | 0.00 | 0.00 |
| 7 | 0.00 | 4.22 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |
| 8 | 0.00 | 0.00 | 0.00 | 11.39 | 0.00 | 0.00 | 0.00 |
| 9 | 0.43 | 2.11 | 0.46 | 1.97 | 0.00 | 0.00 | 0.00 |
| 10 | 0.00 | 0.04 | 0.00 | 0.03 | 0.00 | 0.44 | 0.00 |

Rank 4 counts `heapSizeAndArm` only on stacks containing `executeForEach`. The Workload B run spent 142.48 CPU seconds in the heap walker across all contexts, including 99.56 seconds under enhanced-for execution. Those 99.56 seconds include arbitrary statements in loop bodies and nested calls. Attributing time to eligible relationship reads requires counting which expression invalidated each heap-check window.

Rank 6 counts `AnalyzeWithOptions` samples on stacks containing `runWithCompileGate`, where the runner analyzes a reduced index after exclusions. Workload A and Workload D each made two analysis passes. Their directly attributed retry samples were 0.18 and 6.68 CPU seconds, respectively. Across both passes the same entry point carried 0.67 and 16.19 CPU seconds. Semantic-analysis goroutines with separate stacks fall outside this attribution. Tag the pass on its workers to measure their contribution. Each of the other five suites recorded one analysis and zero excluded classes, so it has zero second-pass savings.

#### Experiments and acceptance checks

1. **Exact heap walk.** Discarded three prototypes. Passing map range locals by address introduced three allocation sites in the recursive walker. A scalar-only pointer boundary restored zero allocations but took 1.66, 1.28 and 1.43 process CPU seconds per 2,000 projection walks against 1.10, 1.43 and 1.29 on the original. A separate map and slice traversal prototype allocated about 983 KB per walk. The benchmark used 512 nested projected EntityDefinition/FieldDefinition rows. Next, run `go test -run '^TestStrictHeapPricedDifferential$' -bench '^BenchmarkStrictHeapShapes$' -benchmem ./internal/vm` and profile a single formula-fields invocation. A future representation change needs an exact full-walk oracle for sharing, cycles, long strings, detached map holders and the first governor exception.
2. **Catalog field misses.** Use the per-pass bitset to rule out missing catalog names after a repeated lookup. Exercise both sparse and nearly complete definitions, including insertions, folded-name collisions, namespace-sensitive custom names and virtual components. Compare complete definitions including explicit project overrides. Use `BenchmarkEnsureStandardPermissionSetFields`.
3. **Unchanged static graphs in strict heap checks.** Measure how often the describe suite revisits the global type map retained by a static field. Prototype reusing the contribution of an immutable graph only when the walk can reproduce all previously visited identities and shared string spans. Compare every sample with `currentHeapSizeFullWalk` after a local aliases a static member, a map holder detaches, or a static is rebound.
4. **Enhanced-for collection reads.** Count full walks at relationship reads in the Workload B formula-field loop. The existing fast path recognizes a local List or Set. Try carrying its proof through a known native relationship read only when provenance, bindings and absence of mutations are established. Compare nested loops, overridden names, alias mutations, context cancellation and the first statement over the heap limit against a forced full walk.
5. **Polling in Apex loops.** Profile the inner `for` in the Workload D performance-logger tests separately from the outer wall-clock read. Try reducing dispatch overhead for the unchanged instruction sequence. Replay the same work counts, deterministic clock reads, governor checks, trace events and loop exits. Time `D-C322.M003` and compare the complete failure payload.
6. **Semantic analysis after compile exclusions.** Count files and method bodies reanalyzed on the reduced index. Trial reusing a validated source parse for unchanged files across passes. Bind names and issue diagnostics against each pass's actual index. Replay Workload D and Workload A, including the order, source locations and wording of every exclusion.
7. **Virtual schema tables.** Inspect the wanted-table set for the nested EntityDefinition.Fields query. Narrow hydration only when the query and callbacks prove exactly which virtual tables and rows are required. Exercise explicit records, shape changes, FLS, relationship aliases and parent/child ordering. Compare returned rows and the allocations attributed to virtualEntityParticleRecord and virtualFieldDefinitionRecord.
8. **Visualforce registry compilation.** Capture CPU under controller compilation and custom component source loading separately. Trial passing the validated controller and component analysis from the same source generation into page registration. Recheck component-only edits, unavailable dependencies and erroneous pages. Compare page registry ordering, selected cases and every diagnostic with a fresh uncached build.
9. **Relationship misses that materialize standard objects.** Test whether the exact empty-feature Developer shape of Workload A can participate in the existing negative relationship index. Compare the index against eager enumeration for every parent and candidate edge in that shape. Retain full materialization for uncertain relationships and mixed feature sets. Compare `A-C002.M001` plus later describe calls in the same transaction.
10. **Org copy at class setup.** Compare the two 1,000-class fixtures. Count which top-level maps and record indexes setup actually writes. Prototype sharing one untouched structure with first-write detachment. Compare the next method's setup rows, list order, generated IDs, rollback behavior, governor state and static variables. Exercise concurrent methods and use the existing isolation benchmarks.

#### Wall-time scenarios for planning

For a sizing comparison, suppose an experiment recovered one quarter of the inclusive CPU samples on its target path and the ratio of wall time to CPU time stayed constant. The entries below are seconds per full run under those assumptions, rounded to 0.01 s. The calculation is `0.25 × sampled path CPU × baseline wall / profiled suite CPU`. The quarter serves as a common planning assumption for all ten experiments. Worker imbalance, allocations, IO and nested call paths can change the outcome. Use the measured A/B results for the catalog change.

| Rank | Workload A | Workload B | Workload C | Workload D | Arithmetic | Arithmetic + setup | Describe |
|---:|---:|---:|---:|---:|---:|---:|---:|
| 1 | 0.00 | 16.91 | 0.13 | 4.18 | 0.00 | 0.00 | 3.15 |
| 2 | 0.14 | 0.18 | 0.04 | 0.12 | 0.03 | 0.03 | 0.01 |
| 3 | 0.00 | 0.02 | 0.02 | 3.26 | 0.00 | 0.00 | 3.03 |
| 4 | 0.00 | 12.02 | 0.03 | 3.24 | 0.00 | 0.00 | 2.56 |
| 5 | 0.00 | 0.00 | 0.03 | 15.65 | 0.00 | 0.00 | 0.00 |
| 6 | 0.04 | 0.00 | 0.00 | 0.57 | 0.00 | 0.00 | 0.00 |
| 7 | 0.00 | 0.51 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |
| 8 | 0.00 | 0.00 | 0.00 | 0.97 | 0.00 | 0.00 | 0.00 |
| 9 | 0.09 | 0.25 | 0.04 | 0.17 | 0.00 | 0.00 | 0.00 |
| 10 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.06 | 0.00 |

For rank 4 the calculation uses heap walks with an enhanced-for frame. That frame covers the loop body as well as collection evaluation. The share caused by eligible relationship reads remains unknown, so these numbers are sensitivity estimates for the broader path. Rank 6 uses only samples carrying both the reduced-index retry and the semantic-analysis entry frames. Separate semantic worker stacks would need pass labels. The five suites with no exclusions have zero potential savings from this change.

### Workload measurements

One baseline process and one candidate process ran serially per project, using four effective workers, an empty duration history, coverage enabled and the built-in performance counters. The command used `--no-serve --no-cache --json --no-progress --code-coverage --perf-json`. The CLI recorded case times and worker phase counters, while a monotonic clock around the process measured wall time.

Acquisition followed the project order shown below. The baseline ran first for Workload A and Workload D. The candidate ran first for the remaining five projects. These observations are single pairs. The repeated focused measurements appear separately.

Wall time covers one complete CLI process per entry. Status counts follow the CLI summary. Pass, fail, skip, compile error, runtime error and unsupported appear in that order.

| Project | Binary | Wall (s) | Exit | Classes | Selected methods | Status counts |
|---|---|---|---|---|---|---|
| Workload A | Base | 2.228 | 1 | 3 | 49 | 23 / 0 / 0 / 26 / 0 / 0 |
| Workload A | Candidate | 2.260 | 1 | 3 | 49 | 23 / 0 / 0 / 26 / 0 / 0 |
| Workload B | Base | 90.539 | 100 | 61 | 322 | 301 / 5 / 0 / 0 / 0 / 16 |
| Workload B | Candidate | 85.973 | 100 | 61 | 322 | 301 / 5 / 0 / 0 / 0 / 16 |
| Workload D | Base | 132.236 | 100 | 368 | 3999 | 825 / 14 / 0 / 3160 / 0 / 0 |
| Workload D | Candidate | 126.256 | 100 | 368 | 3999 | 825 / 14 / 0 / 3160 / 0 / 0 |
| Workload C | Base | 5.876 | 0 | 15 | 484 | 484 / 0 / 0 / 0 / 0 / 0 |
| Workload C | Candidate | 5.995 | 0 | 15 | 484 | 484 / 0 / 0 / 0 / 0 / 0 |
| Arithmetic (1,000) | Base | 1.621 | 0 | 1000 | 1000 | 1000 / 0 / 0 / 0 / 0 / 0 |
| Arithmetic (1,000) | Candidate | 1.415 | 0 | 1000 | 1000 | 1000 / 0 / 0 / 0 / 0 / 0 |
| Arithmetic with @TestSetup (1,000) | Base | 1.814 | 0 | 1000 | 1000 | 1000 / 0 / 0 / 0 / 0 / 0 |
| Arithmetic with @TestSetup (1,000) | Candidate | 1.746 | 0 | 1000 | 1000 | 1000 / 0 / 0 / 0 / 0 / 0 |
| Describe (761) | Base | 16.305 | 0 | 49 | 761 | 761 / 0 / 0 / 0 / 0 / 0 |
| Describe (761) | Candidate | 15.298 | 0 | 49 | 761 | 761 / 0 / 0 / 0 / 0 / 0 |

Positive values are elapsed time saved against the pinned base.

| Project | Saving (s) | Saving (%) |
|---|---|---|
| Workload A | -0.032 | -1.4% |
| Workload B | +4.565 | +5.0% |
| Workload D | +5.980 | +4.5% |
| Workload C | -0.119 | -2.0% |
| Arithmetic (1,000) | +0.206 | +12.7% |
| Arithmetic with @TestSetup (1,000) | +0.068 | +3.7% |
| Describe (761) | +1.007 | +6.2% |

#### Distribution of passing methods

Nearest-rank percentiles use the integer milliseconds recorded for each passing method, including isolated method setup. The total sums method work across workers.

| Project | Binary | Passes | Zero ms | p50 ms | p95 ms | Max ms | Sum ms |
|---|---|---|---|---|---|---|---|
| Workload A | Base | 23 | 4 | 2 | 390 | 420 | 1667 |
| Workload A | Candidate | 23 | 0 | 5 | 461 | 471 | 1986 |
| Workload B | Base | 301 | 15 | 12 | 1282 | 74075 | 156941 |
| Workload B | Candidate | 301 | 14 | 13 | 1333 | 69571 | 154423 |
| Workload D | Base | 825 | 37 | 13 | 132 | 23914 | 57945 |
| Workload D | Candidate | 825 | 52 | 12 | 122 | 20175 | 50949 |
| Workload C | Base | 484 | 47 | 10 | 78 | 1478 | 13197 |
| Workload C | Candidate | 484 | 31 | 10 | 67 | 1639 | 13440 |
| Arithmetic (1,000) | Base | 1000 | 996 | 0 | 0 | 3 | 12 |
| Arithmetic (1,000) | Candidate | 1000 | 995 | 0 | 0 | 2 | 9 |
| Arithmetic with @TestSetup (1,000) | Base | 1000 | 984 | 0 | 0 | 20 | 68 |
| Arithmetic with @TestSetup (1,000) | Candidate | 1000 | 992 | 0 | 0 | 4 | 15 |
| Describe (761) | Base | 761 | 0 | 70 | 119 | 209 | 59352 |
| Describe (761) | Candidate | 761 | 0 | 66 | 113 | 210 | 56084 |

#### Runner phases

All values are milliseconds. Setup and method invocation use cumulative elapsed time across workers. Method window measures the time between first dispatch and join. Report assembly includes coverage planning and attribution. Timers can overlap. A dash marks a phase without observations.

**Workload A**

| Phase | Base (ms) | Candidate (ms) |
|---|---|---|
| Project load | 0.686 | 0.734 |
| Schema load | 1.495 | 1.003 |
| Index build | 9.898 | 12.275 |
| Test discovery | 0.089 | 0.098 |
| Semantic gate | 1161.000 | 1221.163 |
| Org construction | 499.774 | 380.287 |
| Project compile | 19.937 | 15.827 |
| Test compile | 1.778 | 1.395 |
| Class setup | 0.003 | 0.001 |
| Sum of method invocations | 1680.295 | 1996.335 |
| Method execution window | 442.688 | 529.242 |
| Journal rollback | 0.014 | 0.014 |
| Report and coverage assembly | 5.059 | 5.591 |

**Workload B**

| Phase | Base (ms) | Candidate (ms) |
|---|---|---|
| Project load | 4.863 | 10.673 |
| Schema load | 2.646 | 18.131 |
| Index build | 50.669 | 65.083 |
| Test discovery | 0.389 | 0.401 |
| Semantic gate | 1176.277 | 1523.697 |
| Org construction | 705.112 | 601.063 |
| Project compile | 122.399 | 85.679 |
| Test compile | 39.522 | 25.534 |
| Class setup | 9863.735 | 9815.995 |
| Sum of method invocations | 157403.098 | 154853.041 |
| Method execution window | 87509.491 | 83027.625 |
| Journal rollback | 18.580 | 24.106 |
| Report and coverage assembly | 63.668 | 59.579 |

**Workload D**

| Phase | Base (ms) | Candidate (ms) |
|---|---|---|
| Project load | 192.742 | 81.567 |
| Schema load | 159.716 | 53.784 |
| Index build | 1076.251 | 1377.192 |
| Test discovery | 4.148 | 4.357 |
| Semantic gate | 14001.286 | 12728.304 |
| Org construction | 2126.416 | 1640.871 |
| Project compile | 17968.374 | 16495.122 |
| Test compile | 91.545 | 85.918 |
| Class setup | 190.928 | 147.972 |
| Sum of method invocations | 213379.727 | 200609.130 |
| Method execution window | 84167.443 | 80376.848 |
| Journal rollback | 1.571 | 1.421 |
| Report and coverage assembly | 386.194 | 368.378 |

**Workload C**

| Phase | Base (ms) | Candidate (ms) |
|---|---|---|
| Project load | 0.859 | 1.871 |
| Schema load | 0.385 | 1.023 |
| Index build | 39.973 | 63.625 |
| Test discovery | 0.618 | 0.949 |
| Semantic gate | 1002.463 | 852.266 |
| Org construction | 947.338 | 946.951 |
| Project compile | 43.379 | 57.204 |
| Test compile | 69.957 | 45.755 |
| Class setup | 0.008 | 0.008 |
| Sum of method invocations | 13451.687 | 13684.193 |
| Method execution window | 3570.311 | 3834.576 |
| Journal rollback | 0.862 | 0.755 |
| Report and coverage assembly | 51.949 | 68.424 |

**Arithmetic (1,000)**

| Phase | Base (ms) | Candidate (ms) |
|---|---|---|
| Project load | 4.281 | 12.049 |
| Schema load | 0.126 | 0.731 |
| Index build | 43.864 | 118.284 |
| Test discovery | 1.245 | 3.791 |
| Semantic gate | 364.692 | 447.228 |
| Org construction | 981.650 | 557.272 |
| Project compile | 22.981 | 22.946 |
| Test compile | 35.320 | 32.514 |
| Class setup | — | — |
| Sum of method invocations | 137.669 | 140.459 |
| Method execution window | 48.051 | 48.822 |
| Journal rollback | 0.180 | 0.155 |
| Report and coverage assembly | 4.567 | 4.408 |

**Arithmetic with @TestSetup (1,000)**

| Phase | Base (ms) | Candidate (ms) |
|---|---|---|
| Project load | 4.530 | 5.288 |
| Schema load | 0.231 | 0.099 |
| Index build | 55.077 | 87.226 |
| Test discovery | 1.563 | 1.416 |
| Semantic gate | 427.595 | 429.319 |
| Org construction | 657.082 | 662.933 |
| Project compile | 25.437 | 26.835 |
| Test compile | 51.188 | 48.762 |
| Class setup | 1489.146 | 1206.803 |
| Sum of method invocations | 264.134 | 185.564 |
| Method execution window | 437.874 | 349.626 |
| Journal rollback | — | — |
| Report and coverage assembly | 6.659 | 7.744 |

**Describe (761)**

| Phase | Base (ms) | Candidate (ms) |
|---|---|---|
| Project load | 1.186 | 1.768 |
| Schema load | 0.113 | 0.125 |
| Index build | 17.263 | 24.373 |
| Test discovery | 0.445 | 0.441 |
| Semantic gate | 341.891 | 312.854 |
| Org construction | 725.420 | 553.477 |
| Project compile | 23.459 | 20.485 |
| Test compile | 9.789 | 10.674 |
| Class setup | 0.029 | 0.028 |
| Sum of method invocations | 59760.641 | 56502.462 |
| Method execution window | 15041.025 | 14234.613 |
| Journal rollback | 1.050 | 1.147 |
| Report and coverage assembly | 33.898 | 35.081 |

#### Observed setup and isolation costs

Setup is amortized over all selected classes, including compile exclusions. The test compile, report assembly and method invocation columns divide by all selected methods. Invocation time includes VM setup and test code. Clone and rollback cells give call count and mean milliseconds per call. Clone totals accumulate whole milliseconds per call, so clone means are lower bounds. Other means use nanosecond phase timers. In Workload D, 839 methods ran across 64 classes and 3,160 methods were excluded. Using only the executed cases gives 254.33 ms per invocation on the base and 239.11 ms on the candidate. Dividing the setup phase by those 64 classes gives 2.98 and 2.31 ms per class respectively.

| Project | Binary | Setup ms/class | Test compile ms/method | Org clones / ms each | VM clones / ms each | Rollbacks / ms each | Report ms/method | Invocation ms/method |
|---|---|---|---|---|---|---|---|---|
| Workload A | Base | 0.001 | 0.036 | 4 / 0.000 | 24 / 0.125 | 23 / 0.001 | 0.103 | 34.292 |
| Workload A | Candidate | 0.000 | 0.028 | 4 / 0.000 | 24 / 0.083 | 23 / 0.001 | 0.114 | 40.742 |
| Workload B | Base | 161.701 | 0.123 | 72 / 0.861 | 332 / 1.057 | 267 / 0.070 | 0.198 | 488.829 |
| Workload B | Candidate | 160.918 | 0.079 | 72 / 1.028 | 332 / 0.039 | 267 / 0.090 | 0.185 | 480.910 |
| Workload D | Base | 0.519 | 0.023 | 19 / 2.789 | 841 / 0.130 | 826 / 0.002 | 0.097 | 53.358 |
| Workload D | Candidate | 0.402 | 0.021 | 19 / 0.842 | 841 / 0.027 | 826 / 0.002 | 0.092 | 50.165 |
| Workload C | Base | 0.001 | 0.145 | 6 / 1.333 | 485 / 0.021 | 482 / 0.002 | 0.107 | 27.793 |
| Workload C | Candidate | 0.001 | 0.095 | 6 / 0.000 | 485 / 0.014 | 482 / 0.002 | 0.141 | 28.273 |
| Arithmetic (1,000) | Base | 0.000 | 0.035 | 4 / 0.000 | 1001 / 0.012 | 1000 / 0.000 | 0.005 | 0.138 |
| Arithmetic (1,000) | Candidate | 0.000 | 0.033 | 4 / 0.000 | 1001 / 0.011 | 1000 / 0.000 | 0.004 | 0.140 |
| Arithmetic with @TestSetup (1,000) | Base | 1.489 | 0.051 | 1000 / 0.385 | 2001 / 0.016 | 0 / — | 0.007 | 0.264 |
| Arithmetic with @TestSetup (1,000) | Candidate | 1.207 | 0.049 | 1000 / 0.186 | 2001 / 0.015 | 0 / — | 0.008 | 0.186 |
| Describe (761) | Base | 0.001 | 0.013 | 4 / 0.000 | 762 / 0.007 | 761 / 0.001 | 0.045 | 78.529 |
| Describe (761) | Candidate | 0.001 | 0.014 | 4 / 0.000 | 762 / 0.008 | 761 / 0.002 | 0.046 | 74.248 |

#### Slowest classes and methods on the pinned base

Times are the CLI’s whole milliseconds. Class time sums recorded method times, which include method setup and can overlap across workers. A zero can mean a sub-millisecond case or a method excluded before invocation. Ties use the executable name in lexical order. Candidate times refer to the same entries.

**Workload A**

| Rank | Class | Base ms | Candidate ms | Method | Base ms | Candidate ms |
|---|---|---|---|---|---|---|
| 1 | `A-C002` | 842 | 1023 | `A-C003.M005` | 420 | 450 |
| 2 | `A-C003` | 825 | 963 | `A-C002.M001` | 390 | 471 |
| 3 | `A-C001` | 0 | 0 | `A-C002.M003` | 386 | 447 |
| 4 |  |  |  | `A-C003.M004` | 379 | 461 |
| 5 |  |  |  | `A-C002.M004` | 52 | 77 |
| 6 |  |  |  | `A-C003.M002` | 10 | 8 |
| 7 |  |  |  | `A-C003.M003` | 7 | 5 |
| 8 |  |  |  | `A-C002.M005` | 4 | 14 |
| 9 |  |  |  | `A-C002.M010` | 2 | 1 |
| 10 |  |  |  | `A-C002.M007` | 2 | 6 |
| 11 |  |  |  | `A-C002.M006` | 2 | 3 |
| 12 |  |  |  | `A-C002.M002` | 2 | 2 |
| 13 |  |  |  | `A-C003.M007` | 2 | 14 |
| 14 |  |  |  | `A-C003.M008` | 2 | 5 |
| 15 |  |  |  | `A-C003.M006` | 2 | 7 |
| 16 |  |  |  | `A-C003.M001` | 2 | 3 |
| 17 |  |  |  | `A-C002.M009` | 1 | 1 |
| 18 |  |  |  | `A-C002.M008` | 1 | 1 |
| 19 |  |  |  | `A-C003.M009` | 1 | 2 |
| 20 |  |  |  | `A-C001.M022` | 0 | 0 |

**Workload B**

| Rank | Class | Base ms | Candidate ms | Method | Base ms | Candidate ms |
|---|---|---|---|---|---|---|
| 1 | `B-C031` | 74665 | 70175 | `B-C031.M001` | 74075 | 69571 |
| 2 | `B-C053` | 39151 | 42347 | `B-C053.M004` | 24467 | 24552 |
| 3 | `B-C002` | 17045 | 16004 | `B-C053.M005` | 12501 | 15244 |
| 4 | `B-C058` | 6729 | 6230 | `B-C002.M009` | 5255 | 4913 |
| 5 | `B-C047` | 3708 | 3075 | `B-C058.M005` | 5240 | 4412 |
| 6 | `B-C016` | 3333 | 3573 | `B-C002.M006` | 4479 | 3533 |
| 7 | `B-C009` | 2814 | 2739 | `B-C002.M003` | 2746 | 2593 |
| 8 | `B-C055` | 2365 | 2472 | `B-C047.M001` | 2634 | 2046 |
| 9 | `B-C015` | 2310 | 2583 | `B-C002.M002` | 2302 | 2343 |
| 10 | `B-C046` | 1282 | 1333 | `B-C002.M004` | 2049 | 2392 |
| 11 |  |  |  | `B-C009.M001` | 1784 | 1818 |
| 12 |  |  |  | `B-C053.M001` | 1618 | 1824 |
| 13 |  |  |  | `B-C015.M001` | 1534 | 1741 |
| 14 |  |  |  | `B-C016.M001` | 1529 | 1732 |
| 15 |  |  |  | `B-C055.M002` | 1508 | 1711 |
| 16 |  |  |  | `B-C046.M001` | 1282 | 1333 |
| 17 |  |  |  | `B-C047.M002` | 1074 | 1029 |
| 18 |  |  |  | `B-C009.M002` | 1030 | 921 |
| 19 |  |  |  | `B-C031.M002` | 590 | 604 |
| 20 |  |  |  | `B-C058.M006` | 509 | 734 |

**Workload D**

| Rank | Class | Base ms | Candidate ms | Method | Base ms | Candidate ms |
|---|---|---|---|---|---|---|
| 1 | `D-C060` | 77410 | 74466 | `D-C060.M001` | 27824 | 25545 |
| 2 | `D-C322` | 77012 | 74475 | `D-C322.M001` | 27655 | 25623 |
| 3 | `D-C179` | 24850 | 20740 | `D-C060.M002` | 25093 | 24326 |
| 4 | `D-C351` | 10636 | 9383 | `D-C322.M002` | 24740 | 24164 |
| 5 | `D-C359` | 3756 | 3450 | `D-C322.M003` | 24617 | 24688 |
| 6 | `D-C348` | 3479 | 3192 | `D-C060.M003` | 24493 | 24595 |
| 7 | `D-C035` | 2361 | 2698 | `D-C179.M003` | 23914 | 20175 |
| 8 | `D-C337` | 1825 | 2260 | `D-C035.M001` | 2361 | 2698 |
| 9 | `D-C363` | 1815 | 1586 | `D-C351.M001` | 1931 | 1744 |
| 10 | `D-C360` | 1080 | 859 | `D-C363.M010` | 1530 | 1310 |
| 11 |  |  |  | `D-C317.M005` | 770 | 575 |
| 12 |  |  |  | `D-C359.M017` | 763 | 672 |
| 13 |  |  |  | `D-C351.M002` | 736 | 633 |
| 14 |  |  |  | `D-C348.M047` | 717 | 66 |
| 15 |  |  |  | `D-C343.M023` | 627 | 12 |
| 16 |  |  |  | `D-C143.M001` | 617 | 572 |
| 17 |  |  |  | `D-C179.M002` | 567 | 275 |
| 18 |  |  |  | `D-C359.M032` | 436 | 249 |
| 19 |  |  |  | `D-C360.M009` | 400 | 281 |
| 20 |  |  |  | `D-C306.M001` | 373 | 406 |

**Workload C**

| Rank | Class | Base ms | Candidate ms | Method | Base ms | Candidate ms |
|---|---|---|---|---|---|---|
| 1 | `C-C010` | 3982 | 4431 | `C-C009.M071` | 1478 | 1639 |
| 2 | `C-C007` | 3152 | 3157 | `C-C010.M024` | 1009 | 1026 |
| 3 | `C-C003` | 1741 | 2018 | `C-C010.M080` | 679 | 641 |
| 4 | `C-C009` | 1547 | 1744 | `C-C010.M001` | 563 | 550 |
| 5 | `C-C002` | 1266 | 789 | `C-C010.M081` | 375 | 649 |
| 6 | `C-C004` | 753 | 644 | `C-C007.M047` | 181 | 66 |
| 7 | `C-C005` | 507 | 292 | `C-C007.M053` | 157 | 32 |
| 8 | `C-C001` | 191 | 300 | `C-C004.M001` | 135 | 109 |
| 9 | `C-C008` | 18 | 19 | `C-C007.M037` | 133 | 43 |
| 10 | `C-C012` | 13 | 14 | `C-C002.M002` | 123 | 51 |
| 11 |  |  |  | `C-C004.M012` | 121 | 91 |
| 12 |  |  |  | `C-C003.M058` | 114 | 29 |
| 13 |  |  |  | `C-C002.M043` | 106 | 13 |
| 14 |  |  |  | `C-C007.M049` | 104 | 90 |
| 15 |  |  |  | `C-C004.M007` | 102 | 111 |
| 16 |  |  |  | `C-C007.M020` | 102 | 35 |
| 17 |  |  |  | `C-C007.M057` | 100 | 97 |
| 18 |  |  |  | `C-C007.M031` | 100 | 28 |
| 19 |  |  |  | `C-C004.M011` | 92 | 57 |
| 20 |  |  |  | `C-C004.M006` | 91 | 55 |

**Arithmetic (1,000)**

| Rank | Class | Base ms | Candidate ms | Method | Base ms | Candidate ms |
|---|---|---|---|---|---|---|
| 1 | `MathUtil000Test` | 3 | 2 | `MathUtil000Test.adds` | 3 | 2 |
| 2 | `MathUtil001Test` | 3 | 2 | `MathUtil001Test.adds` | 3 | 2 |
| 3 | `MathUtil002Test` | 3 | 2 | `MathUtil002Test.adds` | 3 | 2 |
| 4 | `MathUtil003Test` | 3 | 2 | `MathUtil003Test.adds` | 3 | 2 |
| 5 | `MathUtil004Test` | 0 | 0 | `MathUtil004Test.adds` | 0 | 0 |
| 6 | `MathUtil005Test` | 0 | 0 | `MathUtil005Test.adds` | 0 | 0 |
| 7 | `MathUtil006Test` | 0 | 0 | `MathUtil006Test.adds` | 0 | 0 |
| 8 | `MathUtil007Test` | 0 | 0 | `MathUtil007Test.adds` | 0 | 0 |
| 9 | `MathUtil008Test` | 0 | 0 | `MathUtil008Test.adds` | 0 | 0 |
| 10 | `MathUtil009Test` | 0 | 0 | `MathUtil009Test.adds` | 0 | 0 |
| 11 |  |  |  | `MathUtil010Test.adds` | 0 | 0 |
| 12 |  |  |  | `MathUtil011Test.adds` | 0 | 0 |
| 13 |  |  |  | `MathUtil012Test.adds` | 0 | 0 |
| 14 |  |  |  | `MathUtil013Test.adds` | 0 | 0 |
| 15 |  |  |  | `MathUtil014Test.adds` | 0 | 0 |
| 16 |  |  |  | `MathUtil015Test.adds` | 0 | 0 |
| 17 |  |  |  | `MathUtil016Test.adds` | 0 | 0 |
| 18 |  |  |  | `MathUtil017Test.adds` | 0 | 0 |
| 19 |  |  |  | `MathUtil018Test.adds` | 0 | 0 |
| 20 |  |  |  | `MathUtil019Test.adds` | 0 | 0 |

**Arithmetic with @TestSetup (1,000)**

| Rank | Class | Base ms | Candidate ms | Method | Base ms | Candidate ms |
|---|---|---|---|---|---|---|
| 1 | `MathUtil997Test` | 20 | 0 | `MathUtil997Test.adds` | 20 | 0 |
| 2 | `MathUtil707Test` | 17 | 0 | `MathUtil707Test.adds` | 17 | 0 |
| 3 | `MathUtil123Test` | 7 | 0 | `MathUtil123Test.adds` | 7 | 0 |
| 4 | `MathUtil973Test` | 5 | 0 | `MathUtil973Test.adds` | 5 | 0 |
| 5 | `MathUtil318Test` | 3 | 0 | `MathUtil318Test.adds` | 3 | 0 |
| 6 | `MathUtil319Test` | 3 | 0 | `MathUtil319Test.adds` | 3 | 0 |
| 7 | `MathUtil326Test` | 2 | 0 | `MathUtil326Test.adds` | 2 | 0 |
| 8 | `MathUtil328Test` | 2 | 0 | `MathUtil328Test.adds` | 2 | 0 |
| 9 | `MathUtil329Test` | 2 | 0 | `MathUtil329Test.adds` | 2 | 0 |
| 10 | `MathUtil320Test` | 1 | 0 | `MathUtil320Test.adds` | 1 | 0 |
| 11 |  |  |  | `MathUtil321Test.adds` | 1 | 0 |
| 12 |  |  |  | `MathUtil335Test.adds` | 1 | 0 |
| 13 |  |  |  | `MathUtil348Test.adds` | 1 | 0 |
| 14 |  |  |  | `MathUtil349Test.adds` | 1 | 0 |
| 15 |  |  |  | `MathUtil419Test.adds` | 1 | 0 |
| 16 |  |  |  | `MathUtil704Test.adds` | 1 | 0 |
| 17 |  |  |  | `MathUtil000Test.adds` | 0 | 0 |
| 18 |  |  |  | `MathUtil001Test.adds` | 0 | 0 |
| 19 |  |  |  | `MathUtil002Test.adds` | 0 | 0 |
| 20 |  |  |  | `MathUtil003Test.adds` | 0 | 0 |

**Describe (761)**

| Rank | Class | Base ms | Candidate ms | Method | Base ms | Candidate ms |
|---|---|---|---|---|---|---|
| 1 | `DescribeSuite14Test` | 1434 | 1128 | `DescribeSuite33Test.observe12` | 209 | 65 |
| 2 | `DescribeSuite03Test` | 1426 | 1196 | `DescribeSuite35Test.observe10` | 199 | 68 |
| 3 | `DescribeSuite02Test` | 1412 | 1187 | `DescribeSuite34Test.observe12` | 194 | 63 |
| 4 | `DescribeSuite00Test` | 1404 | 1209 | `DescribeSuite32Test.observe14` | 186 | 64 |
| 5 | `DescribeSuite07Test` | 1376 | 1079 | `DescribeSuite14Test.observe08` | 179 | 70 |
| 6 | `DescribeSuite05Test` | 1367 | 1071 | `DescribeSuite12Test.observe11` | 170 | 68 |
| 7 | `DescribeSuite01Test` | 1361 | 1237 | `DescribeSuite00Test.observe04` | 166 | 64 |
| 8 | `DescribeSuite16Test` | 1349 | 1212 | `DescribeSuite01Test.observe04` | 162 | 77 |
| 9 | `DescribeSuite15Test` | 1338 | 1109 | `DescribeSuite06Test.observe14` | 162 | 63 |
| 10 | `DescribeSuite12Test` | 1329 | 1063 | `DescribeSuite02Test.observe04` | 160 | 76 |
| 11 |  |  |  | `DescribeSuite03Test.observe05` | 159 | 139 |
| 12 |  |  |  | `DescribeSuite03Test.observe04` | 156 | 66 |
| 13 |  |  |  | `DescribeSuite07Test.observe13` | 153 | 64 |
| 14 |  |  |  | `DescribeSuite13Test.observe09` | 151 | 64 |
| 15 |  |  |  | `DescribeSuite15Test.observe08` | 150 | 64 |
| 16 |  |  |  | `DescribeSuite23Test.observe01` | 148 | 111 |
| 17 |  |  |  | `DescribeSuite04Test.observe15` | 144 | 63 |
| 18 |  |  |  | `DescribeSuite05Test.observe13` | 144 | 61 |
| 19 |  |  |  | `DescribeSuite00Test.observe05` | 141 | 140 |
| 20 |  |  |  | `DescribeSuite31Test.observe09` | 140 | 97 |

<details>
<summary>Slowest classes and methods on the candidate</summary>

Each ranking uses the candidate’s own CLI timing data. Class time is the sum of its recorded method times. Entries are ordered by descending whole milliseconds, with ties broken by executable name in lexical order. Zero includes sub-millisecond and excluded cases.

**Workload A**

| Rank | Class | ms | Method | ms |
|---:|---|---:|---|---:|
| 1 | `A-C002` | 1023 | `A-C002.M001` | 471 |
| 2 | `A-C003` | 963 | `A-C003.M004` | 461 |
| 3 | `A-C001` | 0 | `A-C003.M005` | 450 |
| 4 |  |  | `A-C002.M003` | 447 |
| 5 |  |  | `A-C002.M004` | 77 |
| 6 |  |  | `A-C002.M005` | 14 |
| 7 |  |  | `A-C003.M007` | 14 |
| 8 |  |  | `A-C003.M002` | 8 |
| 9 |  |  | `A-C003.M006` | 7 |
| 10 |  |  | `A-C002.M007` | 6 |
| 11 |  |  | `A-C003.M003` | 5 |
| 12 |  |  | `A-C003.M008` | 5 |
| 13 |  |  | `A-C002.M006` | 3 |
| 14 |  |  | `A-C003.M001` | 3 |
| 15 |  |  | `A-C002.M002` | 2 |
| 16 |  |  | `A-C003.M010` | 2 |
| 17 |  |  | `A-C003.M013` | 2 |
| 18 |  |  | `A-C003.M011` | 2 |
| 19 |  |  | `A-C003.M012` | 2 |
| 20 |  |  | `A-C003.M009` | 2 |

**Workload B**

| Rank | Class | ms | Method | ms |
|---:|---|---:|---|---:|
| 1 | `B-C031` | 70175 | `B-C031.M001` | 69571 |
| 2 | `B-C053` | 42347 | `B-C053.M004` | 24552 |
| 3 | `B-C002` | 16004 | `B-C053.M005` | 15244 |
| 4 | `B-C058` | 6230 | `B-C002.M009` | 4913 |
| 5 | `B-C016` | 3573 | `B-C058.M005` | 4412 |
| 6 | `B-C047` | 3075 | `B-C002.M006` | 3533 |
| 7 | `B-C009` | 2739 | `B-C002.M003` | 2593 |
| 8 | `B-C015` | 2583 | `B-C002.M004` | 2392 |
| 9 | `B-C055` | 2472 | `B-C002.M002` | 2343 |
| 10 | `B-C046` | 1333 | `B-C047.M001` | 2046 |
| 11 |  |  | `B-C053.M001` | 1824 |
| 12 |  |  | `B-C009.M001` | 1818 |
| 13 |  |  | `B-C015.M001` | 1741 |
| 14 |  |  | `B-C016.M001` | 1732 |
| 15 |  |  | `B-C055.M002` | 1711 |
| 16 |  |  | `B-C046.M001` | 1333 |
| 17 |  |  | `B-C047.M002` | 1029 |
| 18 |  |  | `B-C009.M002` | 921 |
| 19 |  |  | `B-C058.M006` | 734 |
| 20 |  |  | `B-C031.M002` | 604 |

**Workload D**

| Rank | Class | ms | Method | ms |
|---:|---|---:|---|---:|
| 1 | `D-C322` | 74475 | `D-C322.M001` | 25623 |
| 2 | `D-C060` | 74466 | `D-C060.M001` | 25545 |
| 3 | `D-C179` | 20740 | `D-C322.M003` | 24688 |
| 4 | `D-C351` | 9383 | `D-C060.M003` | 24595 |
| 5 | `D-C359` | 3450 | `D-C060.M002` | 24326 |
| 6 | `D-C348` | 3192 | `D-C322.M002` | 24164 |
| 7 | `D-C035` | 2698 | `D-C179.M003` | 20175 |
| 8 | `D-C337` | 2260 | `D-C035.M001` | 2698 |
| 9 | `D-C363` | 1586 | `D-C351.M001` | 1744 |
| 10 | `D-C360` | 859 | `D-C363.M010` | 1310 |
| 11 |  |  | `D-C359.M017` | 672 |
| 12 |  |  | `D-C351.M002` | 633 |
| 13 |  |  | `D-C348.M046` | 576 |
| 14 |  |  | `D-C317.M005` | 575 |
| 15 |  |  | `D-C143.M001` | 572 |
| 16 |  |  | `D-C337.M072` | 544 |
| 17 |  |  | `D-C306.M001` | 406 |
| 18 |  |  | `D-C359.M023` | 285 |
| 19 |  |  | `D-C360.M009` | 281 |
| 20 |  |  | `D-C179.M002` | 275 |

**Workload C**

| Rank | Class | ms | Method | ms |
|---:|---|---:|---|---:|
| 1 | `C-C010` | 4431 | `C-C009.M071` | 1639 |
| 2 | `C-C007` | 3157 | `C-C010.M024` | 1026 |
| 3 | `C-C003` | 2018 | `C-C010.M081` | 649 |
| 4 | `C-C009` | 1744 | `C-C010.M080` | 641 |
| 5 | `C-C002` | 789 | `C-C010.M001` | 550 |
| 6 | `C-C004` | 644 | `C-C007.M027` | 273 |
| 7 | `C-C001` | 300 | `C-C003.M052` | 218 |
| 8 | `C-C005` | 292 | `C-C003.M051` | 175 |
| 9 | `C-C008` | 19 | `C-C007.M054` | 131 |
| 10 | `C-C012` | 14 | `C-C007.M026` | 122 |
| 11 |  |  | `C-C004.M007` | 111 |
| 12 |  |  | `C-C001.M002` | 110 |
| 13 |  |  | `C-C004.M001` | 109 |
| 14 |  |  | `C-C007.M057` | 97 |
| 15 |  |  | `C-C004.M012` | 91 |
| 16 |  |  | `C-C007.M049` | 90 |
| 17 |  |  | `C-C003.M041` | 88 |
| 18 |  |  | `C-C007.M015` | 85 |
| 19 |  |  | `C-C010.M097` | 84 |
| 20 |  |  | `C-C002.M038` | 76 |

**Arithmetic (1,000)**

| Rank | Class | ms | Method | ms |
|---:|---|---:|---|---:|
| 1 | `MathUtil000Test` | 2 | `MathUtil000Test.adds` | 2 |
| 2 | `MathUtil001Test` | 2 | `MathUtil001Test.adds` | 2 |
| 3 | `MathUtil002Test` | 2 | `MathUtil002Test.adds` | 2 |
| 4 | `MathUtil003Test` | 2 | `MathUtil003Test.adds` | 2 |
| 5 | `MathUtil525Test` | 1 | `MathUtil525Test.adds` | 1 |
| 6 | `MathUtil004Test` | 0 | `MathUtil004Test.adds` | 0 |
| 7 | `MathUtil005Test` | 0 | `MathUtil005Test.adds` | 0 |
| 8 | `MathUtil006Test` | 0 | `MathUtil006Test.adds` | 0 |
| 9 | `MathUtil007Test` | 0 | `MathUtil007Test.adds` | 0 |
| 10 | `MathUtil008Test` | 0 | `MathUtil008Test.adds` | 0 |
| 11 |  |  | `MathUtil009Test.adds` | 0 |
| 12 |  |  | `MathUtil010Test.adds` | 0 |
| 13 |  |  | `MathUtil011Test.adds` | 0 |
| 14 |  |  | `MathUtil012Test.adds` | 0 |
| 15 |  |  | `MathUtil013Test.adds` | 0 |
| 16 |  |  | `MathUtil014Test.adds` | 0 |
| 17 |  |  | `MathUtil015Test.adds` | 0 |
| 18 |  |  | `MathUtil016Test.adds` | 0 |
| 19 |  |  | `MathUtil017Test.adds` | 0 |
| 20 |  |  | `MathUtil018Test.adds` | 0 |

**Arithmetic with @TestSetup (1,000)**

| Rank | Class | ms | Method | ms |
|---:|---|---:|---|---:|
| 1 | `MathUtil725Test` | 4 | `MathUtil725Test.adds` | 4 |
| 2 | `MathUtil407Test` | 2 | `MathUtil407Test.adds` | 2 |
| 3 | `MathUtil495Test` | 2 | `MathUtil495Test.adds` | 2 |
| 4 | `MathUtil560Test` | 2 | `MathUtil560Test.adds` | 2 |
| 5 | `MathUtil645Test` | 2 | `MathUtil645Test.adds` | 2 |
| 6 | `MathUtil628Test` | 1 | `MathUtil628Test.adds` | 1 |
| 7 | `MathUtil720Test` | 1 | `MathUtil720Test.adds` | 1 |
| 8 | `MathUtil797Test` | 1 | `MathUtil797Test.adds` | 1 |
| 9 | `MathUtil000Test` | 0 | `MathUtil000Test.adds` | 0 |
| 10 | `MathUtil001Test` | 0 | `MathUtil001Test.adds` | 0 |
| 11 |  |  | `MathUtil002Test.adds` | 0 |
| 12 |  |  | `MathUtil003Test.adds` | 0 |
| 13 |  |  | `MathUtil004Test.adds` | 0 |
| 14 |  |  | `MathUtil005Test.adds` | 0 |
| 15 |  |  | `MathUtil006Test.adds` | 0 |
| 16 |  |  | `MathUtil007Test.adds` | 0 |
| 17 |  |  | `MathUtil008Test.adds` | 0 |
| 18 |  |  | `MathUtil009Test.adds` | 0 |
| 19 |  |  | `MathUtil010Test.adds` | 0 |
| 20 |  |  | `MathUtil011Test.adds` | 0 |

**Describe (761)**

| Rank | Class | ms | Method | ms |
|---:|---|---:|---|---:|
| 1 | `DescribeSuite09Test` | 1496 | `DescribeSuite09Test.observe08` | 210 |
| 2 | `DescribeSuite11Test` | 1485 | `DescribeSuite11Test.observe07` | 197 |
| 3 | `DescribeSuite10Test` | 1459 | `DescribeSuite08Test.observe08` | 185 |
| 4 | `DescribeSuite08Test` | 1457 | `DescribeSuite10Test.observe07` | 181 |
| 5 | `DescribeSuite17Test` | 1255 | `DescribeSuite08Test.observe09` | 160 |
| 6 | `DescribeSuite01Test` | 1237 | `DescribeSuite17Test.observe04` | 154 |
| 7 | `DescribeSuite47Test` | 1228 | `DescribeSuite10Test.observe08` | 143 |
| 8 | `DescribeSuite16Test` | 1212 | `DescribeSuite11Test.observe08` | 142 |
| 9 | `DescribeSuite00Test` | 1209 | `DescribeSuite19Test.observe03` | 141 |
| 10 | `DescribeSuite18Test` | 1202 | `DescribeSuite00Test.observe05` | 140 |
| 11 |  |  | `DescribeSuite09Test.observe07` | 140 |
| 12 |  |  | `DescribeSuite41Test.observe01` | 140 |
| 13 |  |  | `DescribeSuite46Test.observe14` | 140 |
| 14 |  |  | `DescribeSuite03Test.observe05` | 139 |
| 15 |  |  | `DescribeSuite02Test.observe05` | 138 |
| 16 |  |  | `DescribeSuite25Test.observe01` | 135 |
| 17 |  |  | `DescribeSuite45Test.observe14` | 135 |
| 18 |  |  | `DescribeSuite01Test.observe05` | 134 |
| 19 |  |  | `DescribeSuite16Test.observe05` | 134 |
| 20 |  |  | `DescribeSuite24Test.observe02` | 134 |

</details>

### CPU, allocation and waiting profiles

Profiles use fresh processes with `--no-serve --no-cache --code-coverage --json --no-progress --perf-json perf.json`. Add `--cpu-profile cpu.pprof --mem-profile mem.pprof`. For the isolated invocation add `--class CLASS --method METHOD`, using the highest base-suite method time. `single` is the exploratory selection. When the clean baseline selected another method, `single-clean` profiles that method with an empty `--duration-history`. If all recorded durations round to zero, the existing profile represents the tied highest method. A temporary main-package Go build overlay calls `runtime.SetBlockProfileRate(1)` and `runtime.SetMutexProfileFraction(1)` immediately before `run()`, then writes the `block` and `mutex` profiles after `run()` returns. All four profiles therefore cover the real CLI, including compilation and setup. Inspect with `go tool pprof -top -cum`, `-alloc_space`, or `-focus=apextest.runCase`. CPU is sampled process CPU time. Allocations are sampled lifetime allocation. Each waiting column sums goroutine delays and can exceed process wall. CPU stack scopes can overlap. The runCase column counts stacks retaining that frame. Deep or worker-goroutine stacks can omit it, so use the method timers for elapsed time.

| Workload | Selection | CPU s | runCase CPU s | Alloc MiB | Blocked goroutine s | Mutex wait s |
|---|---|---:|---:|---:|---:|---:|
| Describe fixture | suite | 94.79 | 91.15 | 3611 | 737.84 | 1.794 |
| Describe fixture | DescribeSuite39Test.observe12 (single) | 1.94 | 0.23 | 339 | 12.43 | 0.006 |
| Describe fixture | DescribeSuite33Test.observe12 (single-clean) | 1.86 | 0.13 | 316 | 6.84 | 0.023 |
| Math fixture | suite | 1.95 | 0.11 | 389 | 12.90 | 0.061 |
| Math fixture | MathUtil000Test.adds (single) | 2.15 | 0.00 | 347 | 7.25 | 0.043 |
| Setup fixture | suite | 3.14 | 0.18 | 844 | 16.78 | 0.209 |
| Setup fixture | MathUtil952Test.adds (single) | 2.00 | 0.00 | 358 | 14.35 | 0.079 |
| Setup fixture | MathUtil997Test.adds (single-clean) | 1.84 | 0.00 | 374 | 6.36 | 0.009 |
| Workload B | suite | 187.55 | 147.20 | 6249 | 1011.78 | 6.418 |
| Workload B | B-C031.M001 (single) | 83.89 | 78.04 | 2000 | 297.26 | 0.120 |
| Workload D | suite | 387.44 | 232.59 | 13780 | 1615.35 | 12.466 |
| Workload D | D-C322.M003 (single) | 138.55 | 28.99 | 9715 | 346.06 | 5.433 |
| Workload D | D-C060.M001 (single-clean) | 122.57 | 24.90 | 9806 | 282.41 | 0.947 |
| Workload A | suite | 2.61 | 0.36 | 491 | 10.86 | 0.614 |
| Workload A | A-C002.M001 (single) | 2.61 | 0.34 | 461 | 9.77 | 0.001 |
| Workload A | A-C003.M005 (single-clean) | 3.27 | 0.01 | 481 | 13.55 | 0.013 |
| Workload C | suite | 18.63 | 9.13 | 2194 | 102.17 | 2.279 |
| Workload C | C-C009.M071 (single) | 5.11 | 0.93 | 803 | 44.08 | 0.017 |

The following columns count samples with a matching function on the stack. Values are cumulative CPU seconds at 100 Hz. A zero means no matching sample. Dispatch includes the work called under it. JSON counts VM JSON codecs. SObject relationship lookup reached from an ordinary field read has its own call path. Queueable transaction wrappers surround ordinary execution and are excluded from job execution.

| Workload | Selection | dispatch | SOQL | DML | strings/collections | JSON | date/time | describe | async | platform events | queueables | while loops | sleep/poll | serialization | GC |
|---|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| Describe fixture | suite | 90.97 | 0.00 | 0.04 | 0.22 | 0.00 | 0.00 | 4.32 | 0.00 | 0.04 | 0.00 | 0.00 | 0.00 | 0.17 | 2.20 |
| Describe fixture | single | 0.23 | 0.00 | 0.02 | 0.00 | 0.00 | 0.00 | 0.07 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.18 | 0.07 |
| Describe fixture | single-clean | 0.13 | 0.00 | 0.02 | 0.00 | 0.00 | 0.00 | 0.05 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.14 | 0.13 |
| Math fixture | suite | 0.09 | 0.00 | 0.02 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.12 | 0.16 |
| Math fixture | single | 0.00 | 0.00 | 0.02 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.19 | 0.34 |
| Setup fixture | suite | 0.50 | 0.00 | 0.26 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.15 | 0.30 |
| Setup fixture | single | 0.01 | 0.00 | 0.03 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.19 | 0.09 |
| Setup fixture | single-clean | 0.01 | 0.00 | 0.04 | 0.00 | 0.00 | 0.00 | 0.01 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.13 | 0.08 |
| Workload B | suite | 177.01 | 9.85 | 32.25 | 0.61 | 0.01 | 0.00 | 0.52 | 4.46 | 0.08 | 3.15 | 0.03 | 0.00 | 0.58 | 6.94 |
| Workload B | single | 78.45 | 5.30 | 0.03 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.28 | 1.81 |
| Workload D | suite | 258.41 | 0.91 | 2.86 | 2.88 | 0.00 | 2.66 | 4.73 | 0.00 | 0.00 | 0.00 | 183.36 | 0.00 | 0.79 | 15.95 |
| Workload D | single | 29.11 | 0.49 | 0.02 | 0.00 | 0.00 | 0.36 | 0.10 | 0.00 | 0.00 | 0.00 | 28.98 | 0.00 | 0.34 | 8.79 |
| Workload D | single-clean | 24.98 | 0.09 | 0.02 | 0.01 | 0.00 | 0.30 | 0.06 | 0.00 | 0.00 | 0.00 | 24.90 | 0.00 | 0.24 | 6.98 |
| Workload A | suite | 0.55 | 0.00 | 0.02 | 0.00 | 0.00 | 0.00 | 0.02 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.11 | 0.21 |
| Workload A | single | 0.36 | 0.00 | 0.02 | 0.00 | 0.00 | 0.00 | 0.01 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.09 | 0.13 |
| Workload A | single-clean | 0.48 | 0.00 | 0.02 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.20 | 0.08 |
| Workload C | suite | 14.23 | 0.00 | 0.62 | 1.55 | 0.04 | 0.00 | 3.19 | 0.00 | 0.02 | 0.00 | 0.38 | 0.00 | 0.40 | 1.43 |
| Workload C | single | 1.58 | 0.00 | 0.01 | 0.00 | 0.00 | 0.00 | 1.41 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.39 | 0.32 |

Selected storage, setup and reporting stack samples follow. Org construction and schema loading also appear as elapsed runner phases in the timings table.

| Workload | Selection | setup | org clone | VM clone | static init | triggers | sharing/FLS | coverage | debug | SQLite | rollback |
|---|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| Describe fixture | suite | 0.00 | 0.00 | 0.01 | 10.02 | 0.00 | 0.29 | 0.09 | 0.00 | 0.00 | 0.00 |
| Describe fixture | single | 0.00 | 0.00 | 0.00 | 0.07 | 0.00 | 0.00 | 0.06 | 0.00 | 0.00 | 0.00 |
| Describe fixture | single-clean | 0.00 | 0.00 | 0.00 | 0.05 | 0.00 | 0.00 | 0.04 | 0.00 | 0.00 | 0.00 |
| Math fixture | suite | 0.00 | 0.00 | 0.01 | 0.00 | 0.00 | 0.00 | 0.01 | 0.00 | 0.00 | 0.00 |
| Math fixture | single | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |
| Setup fixture | suite | 0.89 | 0.44 | 0.03 | 0.00 | 0.00 | 0.24 | 0.01 | 0.00 | 0.00 | 0.00 |
| Setup fixture | single | 0.01 | 0.00 | 0.00 | 0.00 | 0.00 | 0.01 | 0.00 | 0.00 | 0.00 | 0.00 |
| Setup fixture | single-clean | 0.01 | 0.00 | 0.00 | 0.00 | 0.00 | 0.01 | 0.00 | 0.00 | 0.00 | 0.00 |
| Workload B | suite | 2.38 | 0.04 | 0.00 | 1.79 | 26.85 | 32.51 | 0.15 | 0.00 | 0.00 | 0.01 |
| Workload B | single | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.06 | 0.11 | 0.00 | 0.00 | 0.00 |
| Workload D | suite | 0.20 | 0.03 | 0.03 | 12.71 | 0.00 | 2.96 | 1.64 | 0.00 | 0.00 | 0.00 |
| Workload D | single | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.36 | 0.00 | 0.00 | 0.00 |
| Workload D | single-clean | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.50 | 0.00 | 0.00 | 0.00 |
| Workload A | suite | 0.00 | 0.00 | 0.00 | 0.01 | 0.00 | 0.00 | 0.01 | 0.00 | 0.00 | 0.00 |
| Workload A | single | 0.00 | 0.00 | 0.00 | 0.01 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 |
| Workload A | single-clean | 0.00 | 0.00 | 0.00 | 0.01 | 0.00 | 0.00 | 0.03 | 0.00 | 0.00 | 0.00 |
| Workload C | suite | 0.00 | 0.00 | 0.03 | 2.79 | 0.00 | 0.70 | 0.12 | 0.00 | 0.00 | 0.00 |
| Workload C | single | 0.00 | 0.00 | 0.00 | 0.00 | 0.00 | 0.02 | 0.04 | 0.00 | 0.00 | 0.00 |

#### Sampled hotspots

- **Describe fixture suite.** Sampled work includes `vm.(*VM).heapSizeAndArm` 74.22 s, `vm.(*VM).runStaticInitializers` 10.00 s, `apextest.orgFromIndexWithError` 0.82 s, `vm.(*VM).classEntryRaw` 0.71 s. Flat CPU was highest in `vm.approxHeapContainer` 22.39 s, `runtime.asyncPreempt` 14.67 s, `internal/runtime/maps.(*Iter).Next` 12.78 s. The largest allocation sites were `vm.(*staticRefIdx).store` 994 MiB, `vm.copySharedDescribeFieldMap` 944 MiB, `maps.clone` 617 MiB. Dominant blocked stacks were `runtime.chansend1 > apextest.runClassMethodIndexes > apextest.runTestPlansWithSetups.func2` 321.15 s, `runtime.selectgo > os/signal.NotifyContext.func1` 95.45 s. The largest mutex entry was `sync.(*Mutex).Unlock > vm.(*VM).fillGlobalDescribeProjectionKeys > vm.(*VM).globalDescribeMapValue > vm.(*VM).call > vm.(*VM).evalExpr > vm.(*VM).evalExpression` 0.724 s.
- **Describe fixture single.** Sampled work includes `apextest.orgFromIndexWithError` 0.70 s, `apextest.semanticGateDiagnostics` 0.48 s, `sema.AnalyzeWithOptions` 0.28 s, `storage.ResolveFieldName` 0.19 s. Flat CPU was highest in `crypto/internal/fips140/sha256.blockSHANI` 0.20 s, `strings.EqualFold` 0.11 s, `runtime.memmove` 0.08 s. The largest allocation sites were `encoding/json/jsontext.(*decoderState).fetch` 17 MiB, `storage.withStandardDescribeCatalogV2MemberBytes` 16 MiB, `storage.ObjectDefinition.Clone` 14 MiB. Dominant blocked stacks were `runtime.selectgo > runtime.ensureSigM.func1` 3.01 s, `runtime.chanrecv1 > main.rootContext.func1` 3.00 s. The largest mutex entry was `sync.(*RWMutex).Unlock > sema.(*semaPlatformNameMemo).canonicalAlias > sema.semaCanonicalPlatformAlias > sema.semaTestCreateStubCall > sema.semaCreateStubReturnTypeFromIR > sema.semaResolvedIRCallReturnType` 0.004 s.
- **Describe fixture single-clean.** Sampled work includes `apextest.orgFromIndexWithError` 0.70 s, `apextest.semanticGateDiagnostics` 0.41 s, `sema.AnalyzeWithOptions` 0.26 s, `sema.(*Analyzer).checkSemaMethodBodyTask` 0.19 s. Flat CPU was highest in `crypto/internal/fips140/sha256.blockSHANI` 0.20 s, `strings.EqualFold` 0.17 s, `runtime.memmove` 0.15 s. The largest allocation sites were `encoding/json/jsontext.(*decoderState).fetch` 16 MiB, `maps.clone` 12 MiB, `reflect.mapassign0` 12 MiB. Dominant blocked stacks were `runtime.selectgo > runtime.ensureSigM.func1` 1.67 s, `runtime.selectgo > os/signal.NotifyContext.func1` 1.67 s. The largest mutex entry was `sync.(*RWMutex).Unlock > sema.(*semaPlatformNameMemo).canonicalAlias > sema.semaCanonicalPlatformAlias > sema.semaTestCreateStubCall > sema.semaCreateStubReturnTypeFromIR > sema.semaResolvedIRCallReturnType` 0.013 s.
- **Math fixture suite.** Sampled work includes `apextest.orgFromIndexWithError` 0.76 s, `apextest.semanticGateDiagnostics` 0.33 s, `sema.AnalyzeWithOptions` 0.17 s, `sema.(*Analyzer).checkSemaMethodBodyTask` 0.17 s. Flat CPU was highest in `crypto/internal/fips140/sha256.blockSHANI` 0.17 s, `internal/runtime/syscall/linux.Syscall6` 0.10 s, `runtime.asyncPreempt` 0.10 s. The largest allocation sites were `encoding/json/jsontext.(*decoderState).fetch` 17 MiB, `reflect.mapassign0` 12 MiB, `storage.ObjectDefinition.Clone` 12 MiB. Dominant blocked stacks were `runtime.selectgo > runtime.ensureSigM.func1` 3.13 s, `runtime.selectgo > os/signal.NotifyContext.func1` 3.13 s. The largest mutex entry was `sync.(*Mutex).Unlock > apextest.recordCloneReason > apextest.cloneRuntimeMachineFor > apextest.runCase > apextest.runJournaledNoSetupPlan > apextest.runNoSetupJournalPlans.func1` 0.017 s.
- **Math fixture single.** Sampled work includes `apextest.orgFromIndexWithError` 0.96 s, `apextest.semanticGateDiagnostics` 0.34 s, `sema.AnalyzeWithOptions` 0.15 s, `sema.(*Analyzer).checkSemaMethodBodyTask` 0.13 s. Flat CPU was highest in `crypto/internal/fips140/sha256.blockSHANI` 0.16 s, `runtime.tryDeferToSpanScan` 0.12 s, `runtime.memmove` 0.11 s. The largest allocation sites were `encoding/json/jsontext.(*decoderState).fetch` 17 MiB, `reflect.mapassign0` 15 MiB, `storage.withStandardDescribeCatalogV2MemberBytes` 14 MiB. Dominant blocked stacks were `runtime.selectgo > runtime.ensureSigM.func1` 2.34 s, `runtime.selectgo > os/signal.NotifyContext.func1` 2.34 s. The largest mutex entry was `sync.(*Mutex).Unlock > typesys.(*WorkspaceSources).loadLogical > typesys.(*WorkspaceSources).load > typesys.projectSymbolFileFromPath > typesys.projectSymbolFiles.func1` 0.017 s.
- **Setup fixture suite.** Sampled work includes `apextest.prepareTestSetupOrg` 0.89 s, `apextest.orgFromIndexWithError` 0.73 s, `apextest.cloneRuntimeOrgForClass` 0.44 s, `apextest.semanticGateDiagnostics` 0.35 s. Flat CPU was highest in `runtime.asyncPreempt` 0.27 s, `strings.EqualFold` 0.20 s, `crypto/internal/fips140/sha256.blockSHANI` 0.15 s. The largest allocation sites were `storage.OrgState.cloneRuntimeFrozenShared` 252 MiB, `vm.newVM` 22 MiB, `storage.Record.Clone` 21 MiB. Dominant blocked stacks were `runtime.selectgo > runtime.ensureSigM.func1` 3.93 s, `runtime.selectgo > os/signal.NotifyContext.func1` 3.93 s. The largest mutex entry was `sync.(*Mutex).Unlock > sync.(*Once).doSlow > sync.(*Once).Do > dml.(*SummaryRelationCache).summaryCandidates > dml.(*Engine).summaryRelationsForChild > dml.(*Engine).recalculateSummaryFieldsForChildren` 0.075 s.
- **Setup fixture single.** Sampled work includes `apextest.orgFromIndexWithError` 0.58 s, `apextest.semanticGateDiagnostics` 0.39 s, `sema.(*Analyzer).checkSemaMethodBodyTask` 0.25 s, `sema.AnalyzeWithOptions` 0.19 s. Flat CPU was highest in `runtime.asyncPreempt` 0.13 s, `crypto/internal/fips140/sha256.blockSHANI` 0.13 s, `internal/runtime/syscall/linux.Syscall6` 0.11 s. The largest allocation sites were `encoding/json/jsontext.(*decoderState).fetch` 18 MiB, `reflect.mapassign0` 15 MiB, `reflect.growslice` 12 MiB. Dominant blocked stacks were `runtime.selectgo > runtime.ensureSigM.func1` 3.44 s, `runtime.selectgo > os/signal.NotifyContext.func1` 3.43 s. The largest mutex entry was `sync.(*Mutex).Unlock > typesys.(*WorkspaceSources).canonicalPhysicalPath > typesys.(*WorkspaceSources).load > typesys.projectSymbolFileFromPath > typesys.projectSymbolFiles.func1` 0.059 s.
- **Setup fixture single-clean.** Sampled work includes `apextest.orgFromIndexWithError` 0.62 s, `apextest.semanticGateDiagnostics` 0.42 s, `sema.AnalyzeWithOptions` 0.22 s, `sema.(*Analyzer).checkSemaMethodBodyTask` 0.22 s. Flat CPU was highest in `crypto/internal/fips140/sha256.blockSHANI` 0.20 s, `internal/runtime/syscall/linux.Syscall6` 0.09 s, `strings.EqualFold` 0.08 s. The largest allocation sites were `encoding/json/jsontext.(*decoderState).fetch` 16 MiB, `encoding/json/v2.makeStructArshaler.func2` 15 MiB, `reflect.mapassign0` 13 MiB. Dominant blocked stacks were `runtime.selectgo > runtime.ensureSigM.func1` 1.53 s, `runtime.chanrecv1 > main.rootContext.func1` 1.53 s. The largest mutex entry was `sync.(*Mutex).Unlock > sync.(*Once).doSlow > sync.(*Once).Do > storage.cachedStandardDefinition > storage.standardCatalogDefinition > storage.EnsureStandardObjectFieldsForFeatures` 0.006 s.
- **Workload B suite.** Sampled work includes `vm.(*VM).heapSizeAndArm` 142.48 s, `vm.(*VM).runTriggers` 26.83 s, `vm.(*VM).executeDML` 19.31 s, `soql.hydrateVirtualSchemaTables` 4.22 s. Flat CPU was highest in `vm.approxHeapContainer` 74.47 s, `internal/runtime/maps.(*Iter).Next` 23.95 s, `runtime.asyncPreempt` 10.01 s. The largest allocation sites were `strings.(*Builder).WriteString` 381 MiB, `soql.virtualFieldDefinitionRecord` 368 MiB, `vm.(*heapVisitSet).visitRef` 355 MiB. Dominant blocked stacks were `runtime.selectgo > os/signal.NotifyContext.func1` 149.41 s, `runtime.selectgo > runtime.ensureSigM.func1` 149.41 s. The largest mutex entry was `sync.(*Mutex).Unlock > sync.(*Once).doSlow > sync.(*Once).Do > storage.buildSpreadTemplateOnce > storage.spreadTemplate > storage.installSpreadObjectWithPlan` 6.019 s.
- **Workload B single.** Sampled work includes `vm.(*VM).heapSizeAndArm` 71.45 s, `soql.hydrateVirtualSchemaTables` 3.07 s, `storage.materializeSpreadSource` 1.40 s, `apextest.semanticGateDiagnostics` 1.26 s. Flat CPU was highest in `vm.approxHeapContainer` 43.83 s, `internal/runtime/maps.(*Iter).Next` 13.40 s, `indexbytebody` 3.98 s. The largest allocation sites were `soql.virtualEntityParticleRecord` 207 MiB, `soql.virtualFieldDefinitionRecord` 187 MiB, `storage.(*ObjectState).PutRecord` 129 MiB. Dominant blocked stacks were `runtime.selectgo > runtime.ensureSigM.func1` 97.75 s, `runtime.selectgo > os/signal.NotifyContext.func1` 97.74 s. The largest mutex entry was `runtime.unlock > runtime.(*mheap).freeSpan.func1 > runtime.systemstack > runtime.(*mheap).freeSpan > runtime.(*sweepLocked).sweep > runtime.sweepone` 0.037 s.
- **Workload D suite.** Sampled work includes `vm.(*VM).executeWhile` 183.36 s, `sema.(*Analyzer).checkSemaMethodBodyTask` 72.28 s, `vm.(*VM).heapSizeAndArm` 53.54 s, `sema.AnalyzeWithOptions` 16.19 s. Flat CPU was highest in `runtime.asyncPreempt` 26.01 s, `vm.approxHeapContainer` 25.00 s, `internal/runtime/maps.memHashAES` 12.79 s. The largest allocation sites were `maps.clone` 1203 MiB, `internal/bytealg.MakeNoZero` 835 MiB, `sema.normalizeNameUncached` 819 MiB. Dominant blocked stacks were `runtime.chansend1 > apextest.runClassMethodIndexes > apextest.runTestPlansWithSetups.func2` 319.43 s, `runtime.selectgo > runtime.ensureSigM.func1` 301.54 s. The largest mutex entry was `sync.(*Mutex).Unlock > storage.(*OrgState).RuntimeGenerationID > vm.metadataLifetimeForOrg > vm.(*VM).ensureMetadataCacheGeneration > vm.(*VM).resolveObjectName > vm.(*VM).localNamespaceSObjectTypeForName` 4.641 s.
- **Workload D single.** Sampled work includes `sema.(*Analyzer).checkSemaMethodBodyTask` 56.95 s, `vm.(*VM).executeWhile` 28.98 s, `sema.AnalyzeWithOptions` 17.94 s, `apextest.semanticGateDiagnostics` 12.02 s. Flat CPU was highest in `runtime.asyncPreempt` 16.58 s, `runtime.cgocall` 8.57 s, `internal/runtime/maps.ctrlGroup.matchH2` 3.94 s. The largest allocation sites were `sema.normalizeNameUncached` 784 MiB, `storage.cloneStandardCatalogDefinition` 599 MiB, `internal/bytealg.MakeNoZero` 521 MiB. Dominant blocked stacks were `runtime.selectgo > runtime.ensureSigM.func1` 243.05 s, `sync.(*WaitGroup).Wait > sema.(*Analyzer).checkMethodBodiesRun > sema.(*Analyzer).checkMethodBodiesRecovering > sema.(*Analyzer).checkMethodBodiesSpeculative > sema.(*Analyzer).checkMethodBodiesWithView > sema.(*Analyzer).analyzeWithOptionsIncremental` 63.72 s. The largest mutex entry was `runtime.unlock > runtime.(*mheap).allocSpan > runtime.(*mheap).alloc.func1 > runtime.systemstack > runtime.(*mheap).alloc > runtime.(*mcentral).grow` 0.564 s.
- **Workload D single-clean.** Sampled work includes `sema.(*Analyzer).checkSemaMethodBodyTask` 52.92 s, `vm.(*VM).executeWhile` 24.90 s, `sema.AnalyzeWithOptions` 12.73 s, `visualforce.compileControllerProject` 6.79 s. Flat CPU was highest in `runtime.cgocall` 8.14 s, `regexp.(*Regexp).tryBacktrack` 4.28 s, `regexp.(*machine).add` 3.62 s. The largest allocation sites were `sema.normalizeNameUncached` 810 MiB, `storage.cloneStandardCatalogDefinition` 609 MiB, `internal/bytealg.MakeNoZero` 541 MiB. Dominant blocked stacks were `runtime.selectgo > runtime.ensureSigM.func1` 84.32 s, `runtime.chanrecv1 > main.rootContext.func1` 84.31 s. The largest mutex entry was `sync.(*RWMutex).Unlock > sema.(*semaPlatformNameMemo).knownReceiver > sema.semaKnownPlatformTypeReceiver > sema.semaProjectTypeShadowsPlatform > sema.semaGovernorType > sema.semaGovernorCallCandidate` 0.125 s.
- **Workload A suite.** Sampled work includes `apextest.semanticGateDiagnostics` 0.81 s, `sema.AnalyzeWithOptions` 0.67 s, `storage.ResolveFieldName` 0.64 s, `apextest.orgFromIndexWithError` 0.45 s. Flat CPU was highest in `strings.EqualFold` 0.42 s, `crypto/internal/fips140/sha256.blockSHANI` 0.15 s, `internal/runtime/maps.(*Iter).Next` 0.12 s. The largest allocation sites were `storage.mergeStandardFields` 29 MiB, `storage.ObjectDefinition.Clone` 25 MiB, `reflect.mapassign0` 18 MiB. Dominant blocked stacks were `runtime.selectgo > runtime.ensureSigM.func1` 2.28 s, `runtime.selectgo > os/signal.NotifyContext.func1` 2.28 s. The largest mutex entry was `sync.(*Mutex).Unlock > sync.(*Once).doSlow > sync.(*Once).Do > storage.buildSpreadTemplateOnce > storage.spreadTemplate > storage.installSpreadObjectWithPlan` 0.590 s.
- **Workload A single.** Sampled work includes `apextest.semanticGateDiagnostics` 0.88 s, `sema.AnalyzeWithOptions` 0.73 s, `storage.ResolveFieldName` 0.64 s, `apextest.orgFromIndexWithError` 0.57 s. Flat CPU was highest in `strings.EqualFold` 0.47 s, `crypto/internal/fips140/sha256.blockSHANI` 0.18 s, `internal/runtime/maps.(*Iter).Next` 0.11 s. The largest allocation sites were `storage.ObjectDefinition.Clone` 31 MiB, `storage.mergeStandardFields` 30 MiB, `encoding/json/jsontext.(*decoderState).fetch` 16 MiB. Dominant blocked stacks were `runtime.selectgo > runtime.ensureSigM.func1` 2.36 s, `runtime.selectgo > os/signal.NotifyContext.func1` 2.36 s. The largest mutex entry was `sync.(*Mutex).Unlock > typesys.(*WorkspaceSources).canonicalPhysicalPath > typesys.(*WorkspaceSources).load > typesys.projectSymbolFileFromPath > typesys.projectSymbolFiles.func1` 0.000 s.
- **Workload A single-clean.** Sampled work includes `apextest.semanticGateDiagnostics` 1.55 s, `sema.AnalyzeWithOptions` 1.13 s, `storage.ResolveFieldName` 0.61 s, `apextest.orgFromIndexWithError` 0.51 s. Flat CPU was highest in `strings.EqualFold` 0.43 s, `internal/runtime/syscall/linux.Syscall6` 0.31 s, `crypto/internal/fips140/sha256.blockSHANI` 0.19 s. The largest allocation sites were `storage.ObjectDefinition.Clone` 30 MiB, `storage.mergeStandardFields` 27 MiB, `sema.(*semaSObjectFieldMapProvider).mergeLayer` 18 MiB. Dominant blocked stacks were `runtime.selectgo > runtime.ensureSigM.func1` 3.30 s, `runtime.chanrecv1 > main.rootContext.func1` 3.30 s. The largest mutex entry was `sync.(*Mutex).Unlock > typesys.(*PlatformViewCache[T]).GetWithExcluded > sema.semaStandardPlatformEnums > sema.semaStandardPlatformEnumValue > sema.semaExplicitPlatformEnumValueType > sema.semaEnumValuePathType` 0.010 s.
- **Workload C suite.** Sampled work includes `vm.(*VM).callSObjectTypeDescribe` 2.84 s, `vm.(*VM).runStaticInitializers` 2.79 s, `vm.(*VM).heapSizeAndArm` 2.66 s, `vm.(*VM).describeSObjectFieldMap` 1.26 s. Flat CPU was highest in `runtime.asyncPreempt` 1.35 s, `strings.EqualFold` 0.73 s, `internal/runtime/maps.ctrlGroup.matchH2` 0.55 s. The largest allocation sites were `vm.(*VM).addSObjectFieldMapEntry` 299 MiB, `internal/bytealg.MakeNoZero` 125 MiB, `vm.sObjectFieldToken` 114 MiB. Dominant blocked stacks were `runtime.chansend1 > apextest.runClassMethodIndexes > apextest.runTestPlansWithSetups.func2` 33.02 s, `runtime.selectgo > os/signal.NotifyContext.func1` 15.58 s. The largest mutex entry was `sync.(*Mutex).Unlock > typesys.currentPlatformSymbolSnapshot > typesys.(*PlatformViewCache[T]).Get > vm.lookupGeneratedPlatformType > vm.(*VM).constructValueWithNamedArgOrder > vm.(*VM).callConstructorWithNamedArgOrder` 0.710 s.
- **Workload C single.** Sampled work includes `vm.(*VM).callSObjectTypeDescribe` 1.39 s, `sema.(*Analyzer).checkSemaMethodBodyTask` 1.11 s, `apextest.orgFromIndexWithError` 0.90 s, `apextest.semanticGateDiagnostics` 0.83 s. Flat CPU was highest in `runtime.asyncPreempt` 0.72 s, `strings.EqualFold` 0.37 s, `crypto/internal/fips140/sha256.blockSHANI` 0.20 s. The largest allocation sites were `vm.(*VM).addSObjectFieldMapEntry` 85 MiB, `vm.sObjectFieldToken` 42 MiB, `storage.ObjectDefinition.Clone` 30 MiB. Dominant blocked stacks were `runtime.selectgo > os/signal.NotifyContext.func1` 11.30 s, `runtime.chanrecv1 > main.rootContext.func1` 11.30 s. The largest mutex entry was `sync.(*RWMutex).Unlock > sema.(*semaCanonicalNames).canonical > sema.semaScopeModel.canonicalName > sema.(*semaScopeModel).declareScopedLocal > sema.(*semaScopeModel).declareLocal > sema.(*Analyzer).collectSemaLocalDecl` 0.005 s.

#### Reproduce the contention overlay

To reproduce contention profiles on the pinned base, create this Go build overlay in a scratch directory and keep the original source tree clean. Run the profile binary on the same project and selection as the timing run.

```sh
scratch=$(mktemp -d)
python3 - "$scratch" <<'PY'
import json
import sys
from pathlib import Path
out = Path(sys.argv[1])
src = Path('cmd/glade/main.go').resolve()
source = src.read_text().replace('"runtime/debug"', '"runtime/debug"\n "runtime"\n "runtime/pprof"')
source = source.replace('os.Exit(run())', '''runtime.SetBlockProfileRate(1)
runtime.SetMutexProfileFraction(1)
code := run()
for _, name := range []string{"block", "mutex"} {
    file, err := os.Create(os.Getenv("GLADE_AUDIT_PROFILE_DIR") + "/" + name + ".pprof")
    if err != nil { panic(err) }
    if err := pprof.Lookup(name).WriteTo(file, 0); err != nil { panic(err) }
    if err := file.Close(); err != nil { panic(err) }
}
os.Exit(code)''')
(out/'main.go').write_text(source)
(out/'overlay.json').write_text(json.dumps({'Replace':{str(src):str(out/'main.go')}}))
PY
go build -overlay "$scratch/overlay.json" -o "$scratch/glade" ./cmd/glade
GLADE_AUDIT_PROFILE_DIR="$scratch" "$scratch/glade" test --project "$PROJECT" \
  --no-serve --no-cache --code-coverage --json --no-progress \
  --perf-json "$scratch/perf.json" --cpu-profile "$scratch/cpu.pprof" \
  --mem-profile "$scratch/mem.pprof" > "$scratch/result.json"
go tool pprof -top -cum "$scratch/glade" "$scratch/cpu.pprof"
go tool pprof -top -alloc_space "$scratch/glade" "$scratch/mem.pprof"
go tool pprof -top "$scratch/glade" "$scratch/block.pprof"
go tool pprof -top "$scratch/glade" "$scratch/mutex.pprof"
```

### Verification

Only `internal/storage` changed in the implementation commit. Its complete ordinary and race runs each produced one failure. Both reproduced the identical assertion diagnostic on the pinned base. `TestStandardSpreadCoreCoversLiteralReferences` reports 17 literal-referenced objects missing from the existing `standardSpreadCoreObjects` catalog. The race run produced no race-detector diagnostics.

| Check | Result |
|---|---|
| `gofmt -l` on all five changed Go files | No files listed |
| `go vet -p 2 ./internal/storage` | Passed |
| Targeted native conformance and field-resolution equivalence | All 5 passed |
| `go test -p 2 -count=1 -timeout=0 ./internal/storage` | 859 passed, 1 failed, 0 skipped (top-level tests) |
| `go test -race -p 2 -count=1 -timeout=0 ./internal/storage` | 859 passed, 1 failed, 0 skipped (top-level tests) |

The four native conformance tests that passed in both modes were `TestKnowledgePicklistVersionNativeConformance`, `TestMessagingMessageTypeNativeConformance`, `TestPlainDeveloperSpreadNativeConformance`, `TestStandardRelationshipOrderNativeConformance`. The added equivalence test also passed in both modes. The targeted run used `-run "NativeConformance|^TestStandardFieldLookupMatchesFieldResolution$"`.

All seven coverage-enabled pairs and all seven default-cache pairs returned identical exit codes and identical ordered outcome bytes after excluding elapsed-time fields. Raw stderr matched for six projects in each configuration. Workload D emitted the same six warnings in the same order. Only the timestamps prepended by the host logger differed.

Both revisions yielded each digest below. It covers the full ordered report after removing only the elapsed-time properties described in the comparison procedure.

| Workload | Coverage on, cold (SHA-256) | Default cache, coverage off (SHA-256) |
|---|---|---|
| Workload A | `dfb8bbb4b5a5add32febb80a490bc63463bc0f3b72cbbaa5adbd69d42735efe8` | `4f7106760766b11723aea204cdaaad18c03facfc4e313287047e6e96d1f01cc7` |
| Workload B | `c50429bc22c1069e9672fc4f803449d1059a80ac42e48c6c3a81001b2779c7ea` | `6f0f600a7f9d74dd63e9657e8b1213e3852ba5c0aa9048e5626f22f071102f11` |
| Workload C | `156bc5458301118d2a9ca5c8e84d918ea9b3314fb9c8d82b40dc6cac653ae2a7` | `62705b70bf60ed9e4be01ccf473bce002806abfcb9d5caedd4b64d53e70cbac5` |
| Workload D | `b42197c726d6249b51da677d47ed70656405eb29e3ee3d2ecdc350d7433498fb` | `cafd2491857b37e769da2f8b19d3b649b5a32ef720eebe153e886c08103d31f8` |
| Arithmetic | `89747965566a3096561f02c16780ebe760df802d91af458f4adae3e1f1f2aadd` | `d37c66379b91f497b94b8d965445d578a5794636490b9139395336a12d634f81` |
| Arithmetic with setup | `105310e620b0266b18d8229f54efe50c602f5c9f032053c063cf580fd8565a0c` | `78bd9620695cb6ffc3ad3161f388d58bef85a4afd707d55fb642a64e907fa682` |
| Describe | `90abc48b765959c8b0a1bb2a2975cde5104246f6b91003fe87ac795da13a6a7b` | `88e23290bf220c99195b494d67004eebaacb6b007888579bd761cccc3ce1f487` |

The repository guard package produced the same four diagnostic lines on the pinned base and this branch. The failing tests were `TestPublicCampaignData` and `TestPublicReleaseData`. None of the four findings involved a changed file. The local pre-review script also requested a `testRuntimeCacheABI` bump for edits under `internal/storage`. The repository instructions reserve that bump for the release cut. This implementation changes a temporary lookup used while building metadata and produces identical cacheable results.

#### Traced Apex method and debug output

Both executables passed `B-C015.M003` in Workload B with `--no-serve --no-cache --code-coverage --json --no-progress --duration-history empty.json --trace trace.json` and the same exact class and method filters. The history file contained `{}`. Each capture had 59 events in the same order, comprising 36 statements, 12 method events, six DML events, one automation event, one describe event, two SOQL events and one limits event. The nine elapsed span durations differed. Replacing only those top-level event `dur` numbers with zero yielded identical trace bytes, including timestamps, source positions, arguments and all 16 governor counters. Coverage and stderr matched. The JSON reports differed only in elapsed times and profile durations derived from those times.

The CLI trace omits System.debug messages. A temporary Go build overlay serialized `result.Debug` and `result.DebugEvents` in `internal/apextest/runner.go` after `machine.DrainTestMethodAsync` for the same invocation. Both builds emitted two INFO messages at trace positions 21 and 55. The ordered messages and structured events matched byte for byte, including levels, message text and positions. Both overlaid runs reproduced the original coverage and duration-stripped trace.

#### Comparing outcome bytes

For each pair, capture each command's exit code before examining the reports. The following comparison preserves the exact JSON representation and ordering of all outcome and coverage bytes. Run it with the two stdout files from the same absolute checkout.

```python
import json, pathlib, re, sys

def outcome(path):
    raw = pathlib.Path(path).read_bytes()
    doc = json.loads(raw)
    data = doc["data"]
    owners = [doc["summary"], data, data["summary"], *doc["tests"]]
    for suite in data["suites"]:
        owners.extend([suite, *suite["cases"]])
    count = 0
    for owner in owners:
        if "durationMs" in owner:
            value = owner.pop("durationMs")
            assert type(value) is int and value >= 0
            count += 1
    trimmed, n = re.subn(rb'^ *"durationMs": [0-9]+,\n|,\n *"durationMs": [0-9]+(?=\n *})',
                           b'', raw, flags=re.M)
    assert n == count and json.loads(trimmed) == doc
    return trimmed

assert outcome(sys.argv[1]) == outcome(sys.argv[2])
```

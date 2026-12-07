# Item 4. Conformance replay setup

No test or product code retained. Measurements used base `9d77076758377cf45f1b860faf714e849daa2991`, Go 1.27.4, CGO and Linux amd64. Each whole replay started a new test process from the same package directory. Go caches were warm. Workloads ran serially with GOMAXPROCS=1, except for the audit's seven-build comparison at GOMAXPROCS=2. Wall times exclude compilation of the test executable.

| Workload | Full path → experiment | Allocations, full → experiment | Decision |
|---|---|---|---|
| API 68, two analyses of the repeated heap-read input | 2.141 → 1.189 ms/op, p=.001 | 484.4 → 243.4 KiB/op, 3,006 → 1,509 allocs/op | All repeat sites together account for at most 1.51% of the whole replay |
| Email org setup including first use | 1.170 → 1.126 s/op, p=1.000 | 162.1 → 148.7 MiB/op, 1.343M → 1.299M allocs/op | Inconclusive |
| Email org setup after one warm row | 216.4 → 228.0 ms/op, p=.912 | 29.83 → 16.41 MiB/op, 163.4k → 119.0k allocs/op | Inconclusive |
| Four original email tests | 58.28 → 53.65 s, p=.280 | See setup benchmarks above | Inconclusive |
| Entire email prefix, including two neighbors | 59.35 → 54.36 s, p=.353 | Same setup change in the original four tests | Inconclusive |
| Seven real CLI builds to fresh vs common destinations | 57.13 → 15.13 s (−73.52%), p<.001 | Harness allocated 118.4 → 123.6 KiB/op in 401 → 398.5 allocs/op | Masks link failures |

Values are benchstat medians, ten samples per arm. Email and CLI process order alternated by pair. Every CLI sample started with an empty private output directory and invoked `go build -o "$target" ../../cmd/glade` seven times from `internal/apextest`. The four-test value sums the four top-level Go test durations within the prefix run. The six-test value measures process wall time.

### API 68

`TestAPI68NativeCaptureConformance` passed in 64.745 s with its existing result of 93/113 native matches. The instrumented replay took 70.347 s, with 69.51 sampled CPU seconds, 8.53 GiB allocated and 35.58M allocations. The 47 deploy index builds and analyses took 27.073 s, 57 anonymous analyses and compilations took 9.687 s, and seven test discovery/compile stages took 0.003 s. The runner already retains the accepted index for its generation. Six repeated stages took 1.065 s. Of that, 1.059 s was a redeployment with a different diagnostic path. Four anonymous repeats and one test repeat totaled under 6 ms. The focused benchmark reused only a successful semantic verdict after rereading identical bytes at the same API and metadata generation. A repeat of the instrumented full path took 71.790 s. Both complete ordered 113-row captures matched byte-for-byte.

### Absent org-wide email

The prototype removed the extra mutable-org clone while retaining every private project root, index load, compile, seeded catalog and row execution. On the pinned Shapes replay, pprof sampled 18.20 CPU seconds, 2.67 GiB and 12.75M allocations. Org construction used 7.04 CPU seconds, including 0.77 s in the removed clone. That clone allocated 557 MiB in the sample. Including the proposed differential in a fresh-process replay took 70.869 s versus 49.092 s for the original prefix.

The original four tests passed all 108 rows on both paths. The experimental `TestAbsentEmailReplayOrgMatchesFullSetup` compared serialized orgs, complete VM results and errors after source/schema edits, API changes and rollback. It exercised DML, an uncaught exception and sibling schema isolation. A full-vs-full control reproduced variable DML trace durations. With the same clock, the differential passed. Separate instrumented runs held input paths and clock fixed and compared every byte of 396 ordered records, including VM results, errors, async output, case reports and native rows. All matched.

### Real CLI builds

Seven build sites serve eight tests. All eight passed in 188.446 s using fresh destinations. The complete capture pair, including a byte comparison of every executable, took 320.150 → 263.130 s. All binaries, eight build frames and 63/129 child frames matched. The full child-output comparison failed on 66 frames. Differing trace fields included project paths, operation IDs and durations. All original assertions passed.

Two independent controls reproduced a masked build failure. First, the contents of a linker response file changed from `--as-needed` to a missing archive. Second, an empty `libctf.so.0` shadowed the native linker dependency in a private library directory with the ordinary Go build flags. In each case the prior destination exited 0 and a fresh target exited 1 with the expected diagnostic. Reinvoking `go build` on the existing binary therefore cannot preserve the original failure check. Separate test processes would not share the destination either.

Linker pprof captured seven links with fresh targets and one with the common target. Their aggregate profiles measured 29.79 → 4.21 CPU seconds, 2.25 GiB → 326.54 MiB of allocated space, and 10.61M → 1.14M allocated objects. These profiles measure the Go linker separately from the benchmark harness and the external system linker.

### Controls and verification

The profiled 1,000-method suite controls measured 855.9 ms, 134.2 MiB and 1.028M allocations without class setup, and 2.754 s, 545.7 MiB and 3.542M with setup. The 64-test cold runtime benchmark measured 451.1 ms, 125.2 MiB and 444.4k allocations. Each median uses ten samples.

On the final Go tree, the 15 original top-level tests passed with `go test -p 2 -count=1 -timeout=0` in 331.996 s and with `-race` in 934.272 s. The selection comprised API 68 capture, the entire absent-email prefix, and every test reaching the seven real CLI build sites. The eight CLI tests accounted for 266 passing test/subtest events, and the six email tests for 116. The experimental Go files were removed after measurement. `gofmt -l` listed no files in scope. `go build -p 2 ./...` and `go vet -p 2 ./internal/apextest` passed.

`go test -p 2 ./internal/repoguard -count=1` failed `TestPublicCampaignData` and `TestPublicReleaseData`. The same command on the untouched pinned base produced byte-identical diagnostic lines for both failures.

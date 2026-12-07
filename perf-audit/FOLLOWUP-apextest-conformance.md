# Apex conformance test wall time

The base was `9326426a6066830ecba3253f7d311f67eb6f7d2b`. The measured candidate was `7048a91fa65ce3710e806941464850b66df67928`. Each test ran in its own Go 1.27.4 process on Linux/amd64 with CGO enabled, an anchored test filter, `-json -count=1 -timeout=0`, and CPU and memory profiles. Wall time spans the top-level run and pass events, including parallel children.

| Test | Before (s) | After (s) | Speedup | Subtests before/after | Technique |
|---|---:|---:|---:|---:|---|
| TestSetMutationAnonymousHelperNativeConformance | 15.56 | 6.32 | 2.46× | 12/12 | Reuse the Go toolchain's linked CLI and run isolated CLI processes two at a time |
| TestInvalidIDLiteralNativeConformance | 25.22 | 9.71 | 2.60× | 59/59 | Use the same executable cache and bounded row concurrency |
| TestDuplicateRuleEvaluationNativeRoutes | 86.85 | 56.31 | 1.54× | 464/464 | Run independent group/API projects two at a time |
| TestGlobalDescribeSubscriberBareAliasNativeConformance | 101.40 | 74.78 | 1.36× | 4/4 | Run independent API/route projects two at a time |
| TestDescribeHolderProjectConcurrentRoutes | 85.76 | 74.57 | 1.15× | 4/4 | Run independent API/namespace projects two at a time, preserving both worker modes and repetitions |
| TestRuntimeBoundaryC02NativeConformance | 32.18 | 15.04 | 2.14× | 61/61 | Reuse exact-input project indexes and linked anonymous runtimes, clone a fresh machine per observation, and run independent named rows concurrently |

All six top-level tests and all 604 subtests had matching outcomes on the two revisions. Three tests reached 2×. The measured reductions on the other three were 35.2%, 26.3% and 13.0%, respectively. All retained changes cleared the 10% threshold.

## Package verification

- `gofmt -l` produced no paths for the changed Go files.
- `go build -p 2 ./...` and `go vet -p 2 ./internal/apextest` passed.
- `go test -p 2 ./internal/repoguard -count=1` failed only in `TestPublicReleaseData`. A separate run of that test on the pinned base produced the same 38 findings at the same paths and lines.
- The CI inventory now records 564 concurrent Apex tests. Five more top-level tests dispatch independent rows concurrently. The describe-holder test was already in the inventory.

## Independent verification

Commit `4a88f42f164f1b82e73e68c7d64074c2247ace91` preserves a separately measured implementation from the same base. Its commit message records the six timing comparisons and the 3.4% parallel-only set-mutation experiment that was dropped in that implementation. The branch above retains its measured set-mutation scheduling and its serial anonymous C02 rows.

All 610 named results and their per-test output matched the base in normal and race runs of the independent implementation. Four other runtime-boundary families matched on all 230 results. The three shard inventory checks passed. The complete scripts suite passed normally and under race, with one existing platform-specific skip. An earlier scripts race run hit an empty PID file in the terminal-interrupt fixture. The pinned base reproduced it, and the full retry passed.

The unsharded Apex race run exceeded the two-second budget in `TestToolingAnonymousDeclarationValidationBudget`. The same check exceeded its budget under race at the pinned base. The dedicated NativeConformance run had 846 passes at its last confirmed checkpoint. Both full checks were still running when the executor disconnected.

## Unsharded package runs

Go ran the complete `internal/apextest` package with `-json -p 2 -count=1 -timeout=0` and an 8 GiB Go memory limit. The race run added `-race`. Command wall time includes compilation. The package duration comes from the final Go JSON event. Counts cover top-level outcomes. The native column counts names containing `NativeConformance`.

| Run | Command wall (s) | Package (s) | Exit code | Pass / fail / skip | Native pass / fail / skip |
|---|---:|---:|---:|---:|---:|
| Base | 24808 | 24631.529 | 1 | 4099 / 1 / 15 | 1507 / 1 / 0 |

The completed base run registered 4,115 top-level tests, including 31 from the external test package. Its sole failing test was `TestSurfNativeConformance`. The `async_options/as03` rows at APIs 62.0 and 67.0 raised a queueable job limit error where the native rows expect duplicate-signature handling. All 610 target outcomes passed.

## Paired run on the four-CPU Cloud host

| Revision | Command wall time | Go package elapsed | Top-level pass / fail / skip |
| --- | ---: | ---: | ---: |
| Base | 7h 51m 06s | 28,170.046 s | 4,099 / 1 / 15 |
| Candidate | 7h 47m 58s | 28,068.543 s | 4,099 / 1 / 15 |

Both runs used `go test -json -p 2 -count=1 -timeout=0 ./internal/apextest` in separate worktrees. The unsharded runs overlapped with other validation on the same four-CPU host. The observed 188-second difference in command wall time includes compilation and startup. The six isolated measurements above totaled 346.97 seconds before and 236.73 seconds after.

All 231,678 named outcomes matched across the two revisions. Each run recorded 231,657 passes, six failure events and 15 skips. The two failing `async_options/as03` observations account for four additional failed parent tests. Both full runs and isolated replays on each revision emitted the same eight diagnostic lines for those observations. The 15 skipped tests require the optional DataWeave runtime. It was absent on this host, and its pinned download returned HTTP 403.

The SHA-256 of the sorted test names and terminal actions matched on both revisions at `8ca1cece4f70653569b83db6b45ffafe62bee4c86fc8b012d33a58b60052a618`. The binaries listed the same 4,115 top-level names in the same order. Only the six targeted families gained parallel Go subtest events. Describe-holder already used concurrent workers.

A warm-cache repeat of the isolated set-mutation test took 10.79 seconds on the base and 3.73 seconds on the candidate. All 36 diagnostic lines from the six isolated test families matched after removing Go source line numbers. In the base profiles, duplicate-rule VM execution accounted for 54% of sampled CPU time, subscriber-describe heap accounting for 79%, and map cloning for 42% of allocated bytes in describe-holder.

With the merged CI manifest, the repository build, vet on Apex and the scripts packages, and all four shard partition, balance and filter checks passed. The scripts suite passed on Linux with 587 top-level passes across five packages and one macOS-only resource-metrics skip. The race runs passed in four scripts subpackages. The root scripts package reached its default ten-minute timeout under host contention and is queued for a full retry with the same timeout.

The six targeted families also passed in a single race-enabled run. All 610 named outcomes and all 36 per-test diagnostic lines matched the base. The four neighboring runtime-boundary families had identical outcomes and output across 230 named tests in the ordinary full runs.

Atomic Go coverage for the six families retained all 2,529 baseline blocks and all 4,109 baseline statements. The candidate additionally exercised a cached filesystem-clock return in `generation_seal.go`. The existing `TestFileClockProbeReusedUntilNextSave` exercised this return on both revisions. Together, the six families and the clock regression covered identical sets of 2,549 blocks and 4,141 statements.

The dedicated NativeConformance check and the unsharded Apex race check on this host are still running.

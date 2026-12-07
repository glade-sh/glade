# Go build setup and local shard executable reuse

Base `9d77076758377cf45f1b860faf714e849daa2991`. The experiments use Linux amd64, Go 1.27.4, CGO enabled, GOMAXPROCS=2, a four-CPU quota and a 16 GiB memory limit. Item numbers refer to the base checkout's `perf-audit/REPORT.md`, sections 2 and 5. The executable comparison uses the local lane's actual `-trimpath` producer and includes checksum verification on each use.

## Build cache

The same whole-module `go build -p 1 -debug-actiongraph=... ./...` took 225.692 s with an empty GOCACHE and 10.875 s on its immediate repeat. Both succeeded with byte-identical empty stdout and stderr. The module cache was populated in both runs. A subsequent `go build -p 2 ./...` passed in 8.080 s. These are single observations. Packing the build-only objects took 0.856 s, hashing the local tar took 0.593 s, verifying it took 0.459 s and extracting into an empty cache took 1.614 s. Those measurements exclude network transfer.

## Digest-keyed cache plan

- Start the producer with an empty private GOCACHE and a verified module cache. Run each lane's existing build commands with its own target, toolchain and flags. Publish a build-only snapshot before any test invocation can populate the test-result cache. Record the producer's wall time, archive size and SHA-256.
- Compute the lookup key over a versioned, unambiguous encoding of the actual input digests. Include source and embedded data, module and workspace files, local replacements and overlays, the Go distribution, target OS/architecture and tuning, experiments, build tags, GOFLAGS, trimpath, race/coverage instrumentation and linker flags. Include the C/C++ compiler, assembler, linker, flags, target SDK, headers and native libraries. A pinned build-image digest can cover its immutable tools and sysroot. Account for the checkout path when paths are embedded. Use separate keys for each release target and for each local build configuration.
- For local edits include the working files, additions and deletions. HEAD alone is insufficient. Honor an explicit caller GOCACHE. Restore only a trusted, exact-key object with verified archive digest into a private cache. On a cache miss or failed verification, discard the partial restore and run the original commands with a fresh cache. Publish atomically. Keep Go's own action-ID validation, native parser checks, test flags and receipt validators active.
- Compare a cold and a restored run at the same checkout path, then repeat in a fresh checkout. Compare executable digests, discovery, failure output and results. Charge publication, transfer, verification, extraction and residual rebuilds separately. The release workflow already restores a cache keyed in part on the target, Go version, go.sum and revision. A comparison with an empty cache alone cannot establish an incremental saving over that release lane.

## Shard equivalence

The unchanged shared-binary helper fails the complete-output comparison. On the VM package it listed the same 5,155 names in the same order, but its discovery trailer omitted the duration. Running `TestHybridLocaleLegacyNeighborNativeConformance` with `-json -count=1 -timeout=30m` produced 20 events through Go and 19 through the helper. The helper omitted the package-level output event containing the Go summary. With `-count=2` the test ran twice on both paths and the event counts were 36 and 35. These differences persist after disregarding timestamps.

The decisive counterexample was `TestLocalCIAddedAfterProduction`. Build the package with `ci-test-binary.py build`, then add a new `_test.go` file containing that test in a checkout at the same revision. Its body calls `t.Fatal("added after producer")`. Compare the full discovery streams and run `-json -vet=off -trimpath -count=1 -timeout=30m -run '^TestLocalCIAddedAfterProduction$'` on both routes. On VM, source discovery gained one name and Go emitted test and package failures (exit 1). The verified binary reported a package pass (exit 0). Its checksum still matched. The fixture existed only in the experiment checkout. A plan and union guard built from the stale registry cannot detect the missing test.

The local runner's existing `LocalAllTest.test_new_shards_and_history_use_workflow_routes` also asserts that both groups receive no `CI_TEST_BIN_DIR`. It passed on this base. The existing `TestCISharedBinaryPreservesExecution` compares terminal verdicts and discovered names, which are narrower than complete evidence bytes. No executable-reuse change has qualified. Delivered saving per full local gate is **0 s**.

## Focused measurements

Ten paired discovery samples per package alternated source/binary and binary/source order. Each sample ran a new process from the repo root, used warm compilation inputs, listed `^Test` and retained stdout, stderr and exit status. The binary route verified the manifest and SHA-256 on every invocation. Some early VM samples overlapped a baseline repoguard run. Benchstat compares wall time.

| Discovery | Registered tests | Go median | Verified binary median | Change |
|---|---:|---:|---:|---:|
| Glade CLI | 1,090 | 4.551 s | 0.951 s | −79.09%, p<0.001 |
| VM | 5,155 | 5.303 s | 0.987 s | −81.38%, p<0.001 |

The ordered name bytes matched on every sample. Both complete discovery streams differed at the package trailer. CLI reproduced the same added-test false pass as VM. With `TestRunVersion` at counts 1 and 2, both routes executed the requested count. Go produced 8 and 12 JSON events and the helper produced 7 and 11. Both packages rejected checksum, toolchain, revision and mode mismatches. The added source file passed those identity checks.

Separate source discovery runs passed `-cpuprofile`, `-memprofile` and `-benchmark mem` to the Go linker. Summing its 33 measured phases gave 258,716,000 bytes in 279,573 allocations for CLI and 258,317,656 bytes in 262,461 allocations for VM. The consumer has zero linker invocations. These counts cover the linker, excluding Python, compiler subprocesses and the test process. CPU pprof attributed 0.80 s (23%) and 0.99 s (31%) respectively to `ld.writeBlock`. Cumulative allocation profiles attributed 97.94 MiB and 100.37 MiB to `loader.(*Loader).LoadSyms`. Separate profiling avoids charging profiler overhead to the table.

A second clean-tree counterexample set `GOFLAGS=-skip=^TestRunVersion$` before both production and consumption and selected that one CLI test with `-run`. Go ran zero tests. The helper ran the excluded test. VM did the same with `TestHybridLocaleLegacyNeighborNativeConformance`, including its three subtests. The manifest matched GOFLAGS in both cases. Copying the environment into the identity does not apply test-driver flags to an executable.

The build-only archive contained 544,358,400 bytes. At a different absolute checkout path the restored whole-module build took 148.870 s, with 81 package builds, one cgo run and five links. The original cold action graph recorded 394 package builds, six cgo runs and five links. The same-path warm graph recorded only five links. In a separate check in the second checkout, `go build -p 2 -o "$out" ./...` took 183.497 s with an empty cache and 10.176 s with the now-warm restored cache. All five executables, including the 206,385,152-byte CLI, compared equal byte for byte. The module enumeration `go list -deps -test ./...` returned 690 rows in 5.587 s.

Ten balanced pairs of `go build -p 1 github.com/glade-sh/apex-parser` used a new empty cache for each cold sample and restored compilation inputs for warm samples. Benchstat medians were 32.886 s and 0.109 s (−99.67%, p<0.001). All 20 commands passed with empty stdout and stderr. Module downloads and cache transport were outside these timings.

With a deliberately malformed package manifest, both real wrappers failed before discovery with byte-identical stdout and stderr on both packages. With a deliberately broken producer and then repaired source, the source path recovered and listed the registry, while both shared paths returned exit 2 for the missing manifest. Warm production into a fresh directory took 9.288 s for CLI and 9.139 s for VM, including hashing. Both binaries matched their first production byte for byte.

## Validation

`gofmt -l` on all tracked Go files returned no paths. `go build -p 2 ./...`, `go vet -p 2 ./scripts ./internal/gladecli ./internal/vm`, local mapping and shard-count checks passed. `go test -p 2 -count=1 ./scripts -run '^TestCISharedBinary'` passed normally and with `-race`. The untouched base failed `go test -p 2 ./internal/repoguard -count=1` at `TestPublicCampaignData` and `TestPublicReleaseData`.

The differential checks in the scratch harness were `test_complete_discovery`, `test_json_and_count`, `test_source_edit_verdict` and `test_inherited_skip`. All ten package/count subcases rejected equivalence. The first two compared the full stdout and stderr bytes and exit code, with no filtering or timestamp normalization. The last two compared failure status and selected test names separately to isolate the semantic changes.

The first full CLI shard took 1,347.596 s via Go and 1,246.162 s via the verified executable. Both exited 1 after the package-summary guard rejected the existing soak-test skip (542 pass, one skip). Validated discovery, plans, selection, chunk regexes and validation summaries matched byte for byte. Complete raw streams, package summaries and top-level verdict order differed. Both runs covered the same ordered selection. This single pair includes test workload variance.

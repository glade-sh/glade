# Apex test suite performance, phase 4

One change passed the 3% and statistical significance gates. Reading reference and currency metadata from a compact catalog reduced median elapsed time for a fresh `glade test` process from **1.817 s to 1.648 s** (−9.29%, p = 0.005, ten runs per binary).

## Workload and measurement

The base was `3c74e07a3c6989cfce82093fc70da502ece953a5` on `origin/int6-fold11-trial`. Both binaries used Go 1.27.4 on Linux amd64 with CGO enabled. The host CPU was an AMD EPYC 9V74. The fixture reproduced `BenchmarkRunTestSuite/methods=1000/setup=true` in `internal/apextest/runner_benchmark_test.go` as an on-disk project. Each of 1,000 classes contained one test method and one `@TestSetup` method that inserted an Account. Each test asserted the sum returned by a shared Apex class.

Each sample timed a complete fresh process running `glade test --project <fixture> --no-serve --no-progress --json`. The comparison used one CPU with `GOMAXPROCS=1`, an equal number of baseline-first and candidate-first pairs, and an untimed warmup at every binary switch. Benchstat compared ten elapsed-time samples per binary. Earlier sequential batches also had ten samples per binary. The sequential comparison for the retained change was 2.071 s versus 1.936 s (p = 0.247). The alternating-order comparisons below control for drift between batches. Every timed run validated the complete JSON report against the baseline, including case order. Only `durationMs` was removed.

| Change tested independently against fold11 | Before | After | Benchstat result | Decision |
| --- | ---: | ---: | --- | --- |
| Read ordered reference fields and currency names from the generated describe projection when checking stub overlays | 1.817 s | 1.648 s | −9.29%, p = 0.005 | Keep |
| Reduce object-header copying and repeated classification in the org clone | 1.946 s | 1.969 s | Median +1.17%, benchstat ~, p = 0.579 | Drop |
| Index optional-field policy rules together for overlay checks | 1.895 s | 1.842 s | Median −2.78%, benchstat ~, p = 0.280 | Drop |

The following samples are elapsed seconds in collection order for each binary.

| Binary | 1 | 2 | 3 | 4 | 5 | 6 | 7 | 8 | 9 | 10 |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| Fold11 | 1.8076 | 1.9993 | 1.8915 | 1.8264 | 1.7821 | 1.9176 | 1.9530 | 1.7213 | 1.7792 | 1.8074 |
| Phase 4 | 1.7083 | 1.6419 | 1.5551 | 1.6363 | 1.8359 | 1.9411 | 1.7166 | 1.6342 | 1.6048 | 1.6543 |

## CPU and allocations

Three application paths stood out in the fold11 CPU profile. Cloning frozen org state (`storage.OrgState.cloneRuntimeFrozenShared`) accounted for 21.26% of inclusive CPU and 42.73% of allocated bytes. Loading the validated disk runtime (`apextest.tryLoadDiskRuntimeWithValidatedInput`) accounted for 12.56% of CPU and 21.75% of allocated bytes. Checking standard field overlays (`storage.standardObjectFieldsNeedWrite`) took 11.11% of CPU. Inclusive samples can overlap. After the change, the overlay check accounted for 5.70% of CPU and its plan builder fell from 7.25% to 2.59%.

Each profile used the same CLI command with `--cpu-profile` and `--mem-profile`, separately from the timed samples. The table gives the first five entries by flat CPU or allocated bytes from `pprof -top` and `pprof -top -alloc_space`. Total sampled CPU was 2.07 s before and 1.93 s after. Total sampled allocation was 738.14 MB before and 737.54 MB after.

| Rank | CPU before | CPU after | Allocated bytes before | Allocated bytes after |
| ---: | --- | --- | --- | --- |
| 1 | `sha256.blockSHANI` 7.25% | `sha256.blockSHANI` 6.22% | `storage.OrgState.cloneRuntimeFrozenShared` 37.24% | `storage.OrgState.cloneRuntimeFrozenShared` 33.99% |
| 2 | `runtime.tryDeferToSpanScan` 4.35% | `linux.Syscall6` 6.22% | `reflect.mapassign0` 4.00% | `reflect.mapassign0` 3.19% |
| 3 | `storage.OrgState.cloneRuntimeFrozenShared` 3.86% | `runtime.memclrNoHeapPointers` 4.15% | `vm.newVM` 2.66% | `storage.ObjectState.CloneRuntimeFrozenDefinition` 2.85% |
| 4 | `maps.memHashAES` 3.86% | `runtime.scanObject` 3.63% | `storage.ObjectState.CloneRuntimeFrozenDefinition` 2.64% | `vm.newVM` 2.80% |
| 5 | `runtime.memmove` 3.86% | `runtime.tryDeferToSpanScan` 3.63% | `storage.Record.Clone` 2.31% | `jsontext.(*decoderState).fetch` 2.25% |

The two discarded candidates used the same fold11 baseline. Their after-profiles are ranked by flat samples.

| Rank | Clone CPU | Clone allocations | Field-policy CPU | Field-policy allocations |
| ---: | --- | --- | --- | --- |
| 1 | `linux.Syscall6` 8.68% | `storage.OrgState.cloneRuntimeFrozenShared` 33.88% | `linux.Syscall6` 7.69% | `storage.OrgState.cloneRuntimeFrozenShared` 34.60% |
| 2 | `sha256.blockSHANI` 5.79% | `reflect.mapassign0` 3.92% | `sha256.blockSHANI` 6.79% | `vm.newVM` 3.27% |
| 3 | `runtime.memclrNoHeapPointers` 5.37% | `storage.(*ObjectState).cloneRuntimeData` 3.10% | `runtime.memmove` 4.52% | `storage.ObjectState.CloneRuntimeFrozenDefinition` 3.25% |
| 4 | `storage.OrgState.cloneRuntimeFrozenShared` 4.55% | `vm.newVM` 2.77% | `storage.OrgState.cloneRuntimeFrozenShared` 3.62% | `reflect.mapassign0` 3.06% |
| 5 | `runtime.memmove` 4.13% | `storage.Record.Clone` 2.14% | `runtime.memclrNoHeapPointers` 3.62% | `jsontext.(*decoderState).fetch` 2.16% |

## Equivalence and validation

The projection covers all 1,256 stub objects present in the embedded V2 describe pack. `TestOverlayFacetsMatchEveryStubCatalogMember` decodes each full member and compares field order, relationship names, ordered targets and currency names. Target availability is evaluated against the installed schema when the plan is built. An injected describe decoder keeps its original lookup path. Regenerating the 47,828-byte projection reproduced the checked-in bytes.

All 1,000 cases passed on both binaries. A second comparison using `--code-coverage` matched the complete ordered report, including line coverage. A separate three-case fixture exercised a query and debug call, an intentional assertion failure and strict query-limit enforcement. The two binaries produced the same exit code, ordered cases, error details, coverage, stderr and trace events after excluding measured time fields. An anonymous Apex run inserted and queried an Account and logged its name. Its full debug log, including cumulative limit usage, matched byte for byte.

| Storage check | Result |
| --- | --- |
| New catalog equivalence test | Passed for every applicable member |
| `go test -p 2 -run NativeConformance ./internal/storage` | All 8 test entries passed |
| `go test -p 2 ./internal/storage` | 8,534 passed, 6 failed, including subtests |
| `go test -p 2 -race ./internal/storage` | 8,534 passed, 6 failed, including subtests. The race detector reported no data races. |
| `go vet -p 2 ./internal/storage` and `gofmt -l` on changed Go files | Passed |

All six failed entries came from three existing tests. The pinned fold11 source reproduced every assertion message in both normal and race builds.

- `TestSpreadSuppressionRestoresLegacyPicklistFingerprint` failed on loading the legacy picklist.
- `TestSpreadSuppressionRestoresPinnedPicklistFingerprint` failed on load, JSON save and gob save. The parent test also reported failure.
- `TestSpreadReleaseNeighborDigest` produced the same serialized digest on fold11 and phase 4.

The storage runs reported zero skipped tests. The existing comparisons covering every standard object's overlay plan, individual field mutations, an installed custom describe decoder and concurrent reads passed. Both discarded prototypes passed their focused equivalence and native tests, and reported the same baseline failures in the full storage package and race runs. To fit the host memory limit, the discarded clone prototype ran its race tests in disjoint groups. The field-policy prototype resumed from the last completed test in a fresh process. Both also ran the decoder fuzz seed corpus. Their named race verdicts matched the retained package run after accounting for the candidate-specific equivalence tests.

The initial repository guard reached Go’s ten-minute timeout during `TestPublicCampaignData`. With `GOMAXPROCS=2`, `go test -p 2 -timeout=0 -count=1 ./internal/repoguard` completed with 3,634 passes, three failures and zero skips. `TestNoCampaignTextInSourceAndTestdata` flagged `grid_h3_open/native-run.md`. `TestPublicCampaignData` and `TestPublicReleaseData` flagged existing files. Every reported path was byte-identical to fold11. The local branch check flags the storage path for a `testRuntimeCacheABI` bump. Section 4 of `docs/WORKFLOW.md` defers that bump to the release cut. The branch check also warns that the equivalence test and implementation share the requested single commit. Its pattern checks passed and its local denylist was empty.

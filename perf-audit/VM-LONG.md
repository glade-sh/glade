# VM test wall time

Measurements started from `9326426a6066830ecba3253f7d311f67eb6f7d2b` on Linux/amd64 with Go 1.27.4, cgo and one Go processor. Each named test runs unsharded in its own process with `go test -p 2 -json -count=1 -timeout=0`, an anchored name, a CPU profile and an allocation profile. Times in the table are the top-level test event's elapsed seconds. The subtest count excludes that event.

| Test | Before s | After s | Subtests before/after | Result and technique |
| --- | ---: | ---: | ---: | --- |
| TestNamesOnlyGlobalDescribeMatchesCompletedSpread | 833.14 | 693.89 | 42/42 | pass, reuse independently cloned, feature-shaped catalog definitions during repeated legacy completions |
| TestCanvasFieldScaling | 276.32 | 287.65 | 11/11 | pass in isolation, original scaling assertions |
| TestCase174DirectUserRecordAccessNative | 115.39 | 78.46 | 400/400 | pass, clone the platform seed and rule out absent permission-row pairs |
| TestStrictHeapShapesMatchFullWalk | 49.20 | 58.48 | 0/0 | pass, slower fixture trial dropped |
| TestURADirectCarryNative | 130.41 | 48.17 | 1206/1206 | pass, clone the completed exact fixture and use the permission-row index |
| TestChildRelationshipFilterCoversEagerOrgs | 63.93 | 41.99 | 0/0 | pass, reuse decoded catalog members and let Go schedule collections during the matrix |
| TestStrictHeapRoutesMatchFullWalk | 34.05 | 28.06 | 27/27 | pass, prepare one indexed project and org per body across its three routes |

All seven isolated runs on the combined source matched every baseline test name and terminal action. Each side passed seven parents and 1,686 subtests. Direct carry reached 2.71×, Case174 1.47×, the child-relationship guard 1.52×, strict heap routes 1.21× and global describe 1.20× against the pinned baseline. Direct carry met the 2× target. Canvas and strict heap shapes retained their original test implementations. The pinned isolated baseline came from the earlier host. All seven after times are from the same resumed host running the combined source. The paired global-describe and fixture trials below separately measure individual changes on one host.

The global-describe baseline recorded 831.33 CPU seconds and about 181 GiB of sampled allocations. Completing the spread consumed 337.31 cumulative CPU seconds, including 42.29 seconds in the source-backed materializer. The legacy route repeatedly constructed plain catalog definitions and refreshed their fields for the org's feature shape. The 42 subtests exercised 660 pairs of eager and lazy executions.

Canvas passed in the isolated baseline run. Its release-host scaling failure remains assigned to the separate Canvas task. The thresholds and all pixel sizes are intact.

Case174 spent 87.90 CPU seconds building synthetic record-access rows and 12.03 seconds seeding platform data. The direct-carry test spent 69.94 and 34.83 seconds in the same two paths. The access fixtures share the same initial seed across 1,606 subtests. Strict heap shapes spent 32.65 seconds checking the heap. The route family spent 13.23 seconds preparing fixtures and 15.95 seconds executing programs. The child-relationship guard spent 14.84 seconds reading catalog member bytes across its 20 independently shaped orgs.

The following baseline fingerprints cover every terminal test event, including the parent. Each hashes the sorted multiset of name/action pairs encoded as compact Python JSON with SHA-256.

```text
TestNamesOnlyGlobalDescribeMatchesCompletedSpread 737a3b64b39ee055241d5cc5b3e2347156cf1a9edf234c4318bb8a6ef6cb1426
TestCanvasFieldScaling 3f90f9e4780480a1cec3141278c5f8c1dd53032217ed7fd1f8643ad49acbcb47
TestCase174DirectUserRecordAccessNative 20901ec9597b26af8e1db3c36e04b4d5734c8f7af7983f688036c81d3aea25e3
TestStrictHeapShapesMatchFullWalk 2fc79f9004cbf92cfb0438667793797a7d7a03cc5b6c6cd487d7e4c7d81af513
TestURADirectCarryNative 743fc32e7e81d8dbd07be1e86e2f817d0dee119568388c72d2f0d629be0e4f4f
TestChildRelationshipFilterCoversEagerOrgs bb1525b5e4118f13a29423f75544dc8c347597c29bf96a9e9d62a1e1cdfa44b1
TestStrictHeapRoutesMatchFullWalk 870824ad852399ca28aaa8249e39b598e4abf2e4eab299c9d064250a92d4a6bc
```

A production trial reused plain catalog definitions during legacy spread materialization. All 42 subtests passed, but wall time increased from 833.14 to 937.60 seconds. Cloning the prepared definitions consumed 63.06 CPU seconds and feature refresh took 190.33 seconds. The storage changes were dropped.

The strict-heap shapes clone trial took 54.27 seconds against 49.20 seconds on the base. Its full-walk comparison passed. The slower clone change was dropped.

The new catalog-seed equivalence check, permission-row equivalence and ambiguity checks, and existing strict-heap fixture isolation check passed. The first full seven-test trial matched all baseline terminal name/action pairs. Canvas took 341.46 seconds with all 11 subtests passing.

Two additional trials used temporary Go overlays. Skipping an impossible namespace lookup for unqualified missing fields passed its old-path comparison and all 400 Case174 subtests. Case174 took 69.24 seconds versus 68.09 without the change, so it was dropped. For the global-describe fixture, two source/legacy owner subtests on the Communities shape took 53.05 seconds with the existing setup and 51.97 seconds with retained decoded catalog entries, frozen definitions and shorter clone lifetimes. The 2.0% improvement fell below 10%, so this change was also dropped.

## Whole-package comparison

Both commands ran unsharded on the same Cloud host with one Go processor and `go test -p 2 -json -count=1 -timeout=0 ./internal/vm`.

| VM package | Pinned base | Combined source |
| --- | ---: | ---: |
| Package wall seconds | 4,291.341 | 3,804.951 |
| Invocation to final JSON event, seconds (approximate, includes compilation) | 4,470.84 | 3,810.22 |
| Top-level tests | 5,169 | 5,171 |
| Subtests | 39,162 | 39,162 |
| Passed / failed / skipped, including subtests | 44,317 / 4 / 10 | 44,319 / 4 / 10 |

Package execution saved 486.390 s (8 min 6 s, 11.3%). Every baseline terminal name/action pair remained. The VM shard inventory check `TestShardPartitionMatchesUnshardedTestSet` passed on both revisions. The two additional passes were `TestSyntheticRecordAccessMatchesFullPermissionScan` and `TestSyntheticGrantParentsKeepsAmbiguousCandidates`. The four failing tests produced identical diagnostic lines on both revisions. All seven named tests passed inside both full runs. The combined terminal name/action fingerprint is `319a701fa7460c1914f947ec09534efddcd8bff1053cc25de3012cf2c4950ce6`.

Both runs recorded the same ten skips. `TestSOQLSafeNavigationBindNativeConformance` captures the `left_member` boundary at APIs 62.0 and 67.0 outside its replay. Those are the two NativeConformance skips. Eight top-level tests require an explicitly installed DataWeave toolchain.

- `TestExecDataWeaveScriptResultCarriers`
- `TestNestedSOQLAPIVersion66`
- `TestNestedSOQLAPIVersion65ThrowsDataWeaveScriptException`
- `TestExecDataWeaveScriptErrorThrowsScriptException`
- `TestExecDataWeaveExcelOutputErrorThrowsScriptException`
- `TestExecDataWeaveMultipleInputsReturnsXMLString`
- `TestExecDataWeaveJsonDateFormatPreservesRecipeFieldOrder`
- `TestExecDataWeaveRecipeConversionsReturnStructuredValues`

In the full run global describe took 859.66 s, Canvas 373.61 s, Case174 70.29 s, strict heap shapes 88.49 s, direct carry 49.00 s, child relationships 43.87 s, and strict heap routes 62.84 s. The shared public-route fixture reduced the 1,392-subtest parent's wall time from 110.82 s to 19.45 s.

Storage also ran unsharded on this host. Its package wall time increased from 544.944 s to 593.164 s (48.220 s, 8.8%). All 8,649 pinned storage events passed again. The combined source passed 8,658 events across 883 parents. The five new equivalence and isolation tests and their four subtests added nine passes. The new parents accounted for 29.25 s in the full run. The combined storage fingerprint is `e4730ee2fe4430af338898e256e0c4b9b92dea035a9a27e38694e3fbf41d7086`.

## Whole-package baseline

The resumed Cloud host ran the pinned base unsharded with Go 1.27.4, cgo, GOMAXPROCS=1 and `go test -p 2 -json -count=1 -timeout=0 ./internal/vm`. Package execution took 4,060.466 s. The command took 4,199.02 s including compilation. All 44,331 started tests reached a terminal event (5,169 top-level and 39,162 subtests). There were 44,317 passes, four failures and ten skips. All seven named tests passed. The sorted terminal name/action fingerprint was `9b79df0d0d5015746b64821667218bede6d8d1354ef86cd29bb76ade6b1ab3c3`.

The base failures were `TestChildRelationshipFilterFeatureListIsComplete` (missing EinsteinVisits), `TestGlobalDescribeNeighborMatchesBase` (neighbor digest), `TestJSONParserDiskCachePayloadIdentity` (disk payload digest), and `TestValuePersistedCacheMatchesParent` (startup payload digest).

A second Cloud baseline on the current host took 4,534.42 seconds from command invocation to exit (4,526.212 seconds in the Go package event). It recorded 5,156 passes, five failures and eight skips at the top level. Including subtests, it recorded 44,315 passes, six failures and ten skips. The failing top-level tests were `TestChildRelationshipFilterFeatureListIsComplete`, `TestGlobalDescribeNeighborMatchesBase`, `TestCanvasFieldScaling`, `TestJSONParserDiskCachePayloadIdentity` and `TestValuePersistedCacheMatchesParent`. Canvas reproduced the scaling failure during this full run.

Build, gofmt and VM vet passed on the earlier fixture revision. Its seven isolated runs passed. The table above uses the subsequent combined revision.

### Additional fixture trials on the resumed host

The full global-describe matrix passed at 1,077.01 s with the same 43 terminal events and fingerprint shown above. The trial retained decoded catalog members and reused each compiled probe per API within its subtest. It sampled 1,070.72 CPU seconds and 178.36 GiB of allocations. Spread materialization used 418.00 cumulative CPU seconds, including 43.62 seconds in the source-backed path. ObjectDefinition.Clone accounted for 30.38 GiB of allocations in the function itself.

Each setup trial ran against a same-host control with the retained setup. Every control and trial reproduced the corresponding baseline name/action fingerprint.

| Incremental trial | Control s | Trial s | Decision |
| --- | ---: | ---: | --- |
| Reuse each compiled global-describe probe and retain decoded catalog members | 1,027.95 | 1,077.01 | Dropped, 4.8% slower |
| Compile each strict-heap shape once per seed | 56.76 | 67.73 | Dropped, 19.3% slower |
| Share registered classes and primed metadata across strict-heap routes | 28.18 | 28.24 | Dropped, 0.2% slower |
| Cache the last exact Case174 fixture by API, object and grant | 70.38 | 65.76 | Dropped, 6.6% faster |

The child-relationship guard built the same 20 orgs for a further trial. Letting Go schedule collection during the matrix took 45.38 s against 55.55 s with 15 forced collections. Both profiled binaries passed. Peak RSS increased from 974,872 to 1,431,872 KiB. The change affects this test only. The guard still restores catalog eviction and releases its decoded members during cleanup.

### Parallel subtest setup measurements

Another unsharded baseline took 4,291.341 seconds of package time. Its 44,331 terminal events, four top-level failures and ten skips matched the first baseline fingerprint. The named parents took 1,041.42 s (global describe), 375.28 s (Canvas), 131.18 s (Case174), 80.67 s (heap shapes), 170.37 s (direct carry), 69.29 s (child relationships) and 68.19 s (heap routes).

The wall interval between a parent's run and terminal JSON events includes its parallel children. On this host `TestOrgObjectAvailabilityPublicNativeRoutes` took 110.815 seconds for 1,392 cases built from three feature phases. `TestCase174AccessMatrix`, `TestCase174OverloadControls` and `TestCase174AnonymousSystemControls` took 20.066, 4.760 and 15.047 seconds.

Paired unsharded runs compared the additional fixture changes against the retained branch setup on one host. Each of the 3,704 terminal name/action pairs matched. Wall seconds include parallel child execution.

| Test | Control s | Trial s | Subtests before/after | Fixture change |
| --- | ---: | ---: | ---: | --- |
| TestOrgObjectAvailabilityPublicNativeRoutes | 106.02 | 18.34 | 1392/1392 | Clone a seed for each exact feature phase |
| TestCase174AccessMatrix | 18.26 | 8.41 | 360/360 | Clone the deterministic platform seed before applying each fixture |
| TestCase174OverloadControls | 3.86 | 1.62 | 75/75 | Reuse the same platform seed in the shared control helper |
| TestCase174AnonymousSystemControls | 12.55 | 5.61 | 264/264 | Same control helper |
| TestChildRelationshipFilterCoversFeaturePairSample | 25.13 | 20.86 | 0/0 | Retain immutable decoded members across all eight independent orgs |
| TestURADirectCarryNative | 71.09 | 48.36 | 1206/1206 | Clone the completed fixture for the exact sharing model, API, object and grant |
| TestCase174DirectUserRecordAccessNative | 64.79 | 60.90 | 400/400 | Dropped the per-API grant-fixture cache after a 6.0% gain |

The URA fixture cache holds at most 11 seeds for one sharing-model/API pair at a time. Each probe creates its own runtime org and VM. The 1,206 Apex executions, transport assertions and native comparisons still run in their original order.

## Verification checkpoint

The production build passed with `go build -p 2 ./...`. The earlier fixture revision passed VM vet and all 97 selected top-level NativeConformance tests (4,188 passes and two skips including subtests). Repoguard reported 38 findings in two files identical to the pinned base. On that run 113 other top-level repoguard tests passed.

All changed Go files at `e5e1b20b0f53e13614db712c0d7afb420e7a602d` passed formatting. The initial full VM race run on these test fixtures was superseded when the bounded storage implementation landed. The ordinary VM run compiled before the latest test-only fixtures was superseded. Its partial output is excluded from the whole-package comparison.

### Bounded legacy spread definitions

The same-host profiled control took 904.15 s and the bounded implementation took 693.89 s (1.30×, 23.3% less time). Both ran the same 660 eager/lazy pairs and passed the parent and all 42 subtests with the baseline fingerprint. The CPU profile attributed 364.48 s to spread materialization before and 203.96 s after. Field refresh accounted for 159.93 s before and 60.35 s after. Sampled allocations fell from 181.17 GiB to 152.85 GiB. The observed peak resident sizes were 1,694,260 KiB and 1,681,904 KiB.

Sibling clones still materialize the spread inside Apex. They can reuse the final definition of a newly installed, catalog-only object for an identical feature list and record-type presence. Each installation gets its own writable fields and relations. The original path handles existing objects, currency overlays, objects that produce record-type rows, intermediate pruning inputs and replacement catalogs. Legacy entries use the existing spread field budget and release their cells on eviction.

Two Communities owner subtests took 45.45 s in a preliminary control. Reusing only the refresh result took 44.24 s (2.6% faster) and was dropped. An unbounded prototype passed the full matrix in 734.17 s but kept definitions for each live seed and used 1,948,052 KiB peak RSS. Only the bounded version is in the branch.

Five new storage tests passed, including four feature-shape subtests, in 36.47 s. They compare definitions, records, indexes, schema generation and spread transitions against the original materializer, mutate returned fields, exercise budget eviction and rebuild, check feature-key boundaries, and cover persisted equality and an initially nil object map. All 21 changed Go files passed `gofmt -l`.

### Combined source verification

All seven named tests were profiled individually on source revision `a7378d67b45adaadbcd3c57e054952ce5f447f2f`. Each matched its pinned fingerprint above. The build passed with `go build -p 2 ./...`. Vet passed with `go vet -p 2 ./internal/storage ./internal/vm`. NativeConformance passed all 97 selected VM parents (4,188 passes and two existing skips including subtests) and all four selected storage parents (eight passes including subtests).

Repoguard passed 113 top-level tests and failed `TestPublicReleaseData`. The 38 diagnostic lines matched the previous run byte for byte across the same two untouched files. Its 3,644 terminal name/action pairs also matched.

A separate pinned-base run of `TestPublicReleaseData` reproduced all 38 diagnostics in the same order. The SHA-256 of the newline-joined, trimmed diagnostic lines is `09d673e8af48db84bd91a9ce18cac4f947520a917c5a224d8ec8349ac978c007` for both the base and the retained fixture revision. The combined-source run matched those diagnostics as well.

The full VM race command `go test -p 2 -race -json -count=1 -timeout=0 ./internal/vm` took 15,234.767 s of package time and 15,415.44 s from invocation to exit. The detector reported zero races. The command exited 1 with 5,154 passing, six failing and eight skipped parents. Including subtests, 44,311 passed, seven failed and ten skipped. All seven named parents and their 1,686 subtests passed, as did both new permission-index tests. The terminal name/action fingerprint is `f6e06a2336b50fbe23374e3d757770bc53ba2f12641f6ba732c6a03d2f07da9d`.

Four failures emitted the same ordered diagnostics as the ordinary pinned base. Two elapsed-time guards also failed under race instrumentation. `TestBulkPrivateCaseShareBudget` took 1.356232 s against a 1 s limit. `TestCompositeAliasRemovalWorkBudget` took 2.000066 s against a 2 s limit.

The full storage race check passed with `go test -p 2 -race -json -count=1 -timeout=0 ./internal/storage` in 4,641.599 s. All 8,658 events passed across 883 parents, including every new test. The detector reported no races. The existing build tags select `TestStubReferenceFieldsBudgetEnforcedInNormalBuilds` in ordinary builds and `TestStubReferenceFieldsBudgetNotEnforcedUnderRace` in race builds. Every other terminal name/action pair matched the ordinary run. The race fingerprint is `bda6a7196ba0714d070ff21ec50cbaee3dac5980dacb92375b2e59817262b4a6`.

Each timing guard passed when run together under `-race -count=1` on the base and combined source. Five repetitions in one process produced one additional combined Case query overrun (1.054449 s) and none on the base. In eight fresh-process pairs with alternating revision order, both guards passed in every process. The Case query median was 0.805 s on the base and 0.830 s on the combined source. The Case update medians were both 0.835 s. Composite alias removal medians were 1.170 s and 1.115 s. The guards kept their original thresholds throughout. The composite operation reaches no changed code. The Case guard uses an individually populated org and queries Case directly, so the new index and spread cache are inactive.

The pinned checkout already records both timing failures in an earlier VM race suite. Composite alias removal exceeded 2 s in its shard, then passed alone on both revisions. The private Case guard exceeded 1 s in its shard and in isolation on the historical base (1.19 s) and candidate (1.77 s). Both regular builds passed both guards. That report's base, `3c74e07a3c6989cfce82093fc70da502ece953a5`, is an ancestor of this task's pinned revision. The source files for the two timing guards are identical across that interval and this branch. [Earlier VM race measurements](../docs/perf/v040-phase4-dml.md)

A full pinned-base VM race run, to compare these elapsed-time guards in whole-package order, did not finish on the Cloud host. No result is recorded. It remains for a host run.

### Local resume check

The resumed local run did not change any code. On this head, `go build -p 2 ./...`, `gofmt -l` on `internal/storage` and `internal/vm`, and `go vet -p 2 ./internal/storage ./internal/vm` passed. `go test -p 2 -count=1 ./internal/repoguard` failed only `TestPublicReleaseData`. Its 38 diagnostic lines matched a run on the pinned base line for line. No VM or storage tests ran locally.

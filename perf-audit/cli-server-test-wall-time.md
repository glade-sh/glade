# CLI and server test wall time

The baseline was `9326426a6066830ecba3253f7d311f67eb6f7d2b`. Measurements used Linux, Go 1.27.4, CGO and four CPUs. Each before/after pair used the same host. Individual tests ran with `go test -p 2 -json -count=1 -timeout=0` and CPU and memory profiles. Wall times include parallel children.

| Test | Before (s) | After (s) | Speedup | Subtests before / after | Technique |
| --- | ---: | ---: | ---: | ---: | --- |
| TestRunMalformedProjectsAndFlagsNeverPanics family, four CLI shards | 41.874 | 19.524 | 2.14× | 0 / 0 | Distribute the path, metadata and flag matrices across three existing shards. The family grew from one top-level test to three. |
| TestInt6ProbeNativeConformance | 285.767 | 107.360 | 2.66× | 1,362 / 1,362 | Replay up to four isolated projects concurrently. Rows with identical named-test setup share outcomes after setup succeeds. A later row retries failed setup with its own project. |
| TestFuzzySurnameSubstitutionHostRoutes | 92.74 | 27.25 | 3.40× | 72 / 72 | Compile the controller and request template once per API version. Each route gets its own server and cloned org and checks the runtime setup result. |

All named tests passed at both revisions. The native probe and surname route runs matched every subtest name and outcome, including all API versions and routes. The malformed family grew from one passing test to three. An audit recorded the initial project digest (filenames and contents), case number and complete argument list for every real CLI invocation. All 18,228 calls matched in the same order when the three groups were concatenated in original matrix order.

The malformed-family timing started four prebuilt package test processes together with the release shard selector, the family name filter and each revision’s scheduling table. Serial family time was 40.40 s before and 40.48 s after. An additional split was discarded after the median four-shard time rose from 15.38 s to 18.44 s in a separate trial. CLI subprocess tests already reused the package test binary.

Baseline CPU profiles attributed 27% of malformed-test samples to exec org construction and 32% of native-probe samples to VM execution. The server spent 50% of sampled CPU in HTTP dispatch and 10% rebuilding request runtimes. A second paired surname run measured 72.033 s before and 26.848 s after. An intermediate probe implementation measured 375.91 s before and 134.80 s after, before restoring retry behavior for failed group setup.

## Whole-package verification

Each unsharded package ran in a separate process with `go test -p 2 -json -count=1 -timeout=0`. Elapsed times come from the package results in Go’s JSON stream. Counts include top-level tests and subtests.

| Package | Before (s) | After (s) | Before pass / fail / skip | After pass / fail / skip |
| --- | ---: | ---: | ---: | ---: |
| internal/gladecli | 1,821.717 | 1,575.162 | 8,781 / 7 / 83 | 8,784 / 6 / 83 |
| internal/server | 977.525 | 714.578 | 7,016 / 0 / 2 | 7,016 / 0 / 2 |

All 3,207 CLI and 2,021 server results under top-level `NativeConformance` tests passed. All 7,018 server outcomes matched the baseline. The CLI gained the two passing malformed groups. A stale DAP duration entry now names the live test, making `TestShardPartitionMatchesUnshardedTestSet` pass with the existing assertion. One DataWeave subtest embeds its generated temporary directory in its name. The CLI baseline counts were also checked in a 2,451.241 s run paired with the intermediate 1,985.492 s run. An intermediate server run took 832.603 s.

Four existing CLI top-level failures reproduced before and after. `TestDocumentedApexExamples` failed at lines 183 and 197 of `docs/conformance/v040-apiver-gaps.md`. The other failures were `TestTestJSONRowsCapNativeResultMessage`, `TestDevTestAndReportShowKeepFullFailureMessage` and `TestPluginsListJSONCancellationCleansUpLinkedExecutableDescendant`.

Formatting, `go build -p 2 ./...`, vet on both touched packages, and the scripts inventory, concurrency, race-sample and lane checks passed. The full repoguard run failed `TestPublicReleaseData`. A separate checkout of the exact base reported the same 38 findings. All were outside the changed files.

## Race verification

The full CLI race run took 10,740.843 s and recorded 8,782 passes, 8 failures and 83 skips. The detector reported zero data races. In addition to the four ordinary top-level failures, `TestHomeCLIStatusRoutesTwoProcessesPendingInstall` hit its existing two-second toolchain status deadline. The same Doctor route and busy-install verdict reproduced under race instrumentation at the base revision. All 1,362 probe rows and all three malformed groups passed. An earlier 11,905.689 s full CLI race run matched all 8,873 ordinary candidate outcomes and also reported zero data races.

The intermediate full server race run passed in 7,074.220 s with 7,016 passes, two skips and zero race reports. Separate race runs passed all 72 surname subtests with four concurrent routes and all four subtests in the opt-in browser conformance test.

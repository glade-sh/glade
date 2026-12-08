# LWC compile conformance timings

The final integration comparison saved 19 minutes 6.71 seconds (10.2%) with the three retained harness changes. The local L11 race controls led to withdrawal of the L11 scheduling and storage experiments. [Final timing table and decision](../../perf-audit/FOLLOWUP-lwc-conformance.md)

The unsharded compile package ran **20 minutes 57.80 seconds faster** on the matched host, from 10,716.21 to 9,458.41 seconds (11.7%). All 1,998 tests and subtests passed on both revisions in the same per-parent order. In isolated measurements, L10 ran 2.47× faster, L19 part 3 ran 1.42× faster and the compiler sweep ran 9.81× faster. L10 and the sweep met the 2× target. L19 part 3 reduced elapsed time by 29.4%. The three retained changes are confined to the test harness.

The baseline is `9326426a6066830ecba3253f7d311f67eb6f7d2b`. Each focused measurement ran the full named Go test once in a fresh process, with the Node compiler and Chromium available. The runs used Go 1.27.4, Node 24.22.3, Playwright 1.60.0 and Chromium 156.0.8078.79 with CGO enabled, `-p 2`, `-count=1`, `-timeout=0` and both CPU and memory profiles. Elapsed seconds come from terminal `go test -json` events. A host lock serialized the measured processes. The table pairs runs on the same host with `GOMAXPROCS=1`. Separate observations below include host-default Go parallelism. The release-host measurements in the task used different hardware.

| Test | Before s | After s | Subtests before/after | Technique |
| --- | ---: | ---: | ---: | --- |
| TestL04SalesforceConformance | 84.61 | 73.87 | 0/0 | Keep the original six workers. |
| TestL07SalesforceConformanceAPI59Part1of2 | 362.70 | 360.35 | 0/0 | Retain the ordered Apex page and both native observation windows. |
| TestL07SalesforceConformanceAPI59Part2of2 | 361.14 | 358.20 | 0/0 | Retain the ordered Apex page and both native observation windows. |
| TestL07SalesforceConformanceAPI67Part1of2 | 362.54 | 359.03 | 0/0 | Retain the ordered Apex page and both native observation windows. |
| TestL07SalesforceConformanceAPI67Part2of2 | 361.25 | 357.89 | 0/0 | Retain the ordered Apex page and both native observation windows. |
| TestL07SalesforceConformanceAPI68Part1of2 | 362.72 | 358.68 | 0/0 | Retain the ordered Apex page and both native observation windows. |
| TestL07SalesforceConformanceAPI68Part2of2 | 360.94 | 357.83 | 0/0 | Retain the ordered Apex page and both native observation windows. |
| TestL09SalesforceConformancePart1of2 | 365.76 | 355.78 | 1/1 | Retain the three sequential API passes and page cache history. |
| TestL10SalesforceConformance | 573.15 | 232.43 | 1/1 | Give the next independent read to an available browser page. Keep every route and its 30-second observation window. |
| TestL11SalesforceConformanceAPI67 | 690.99 | 553.84 | 0/0 | Retain the original browser and Apex paths after reproducing the API 67 race-mode failure on the base. |
| TestL11SalesforceConformanceAPI68 | 654.92 | 540.12 | 0/0 | Retain the original browser and Apex paths shared with API 67. |
| TestL19SalesforceConformancePart3of3 | 522.28 | 368.62 | 1/1 | Overlap the ordinary project with the two isolated control projects. Each project retains its own browser and org. |
| TestL22SalesforceConformance | 354.25 | 319.86 | 3/3 | Retain the three-worker schedule. |
| TestL23SalesforceConformance | 209.99 | 144.60 | 0/0 | Retain the original six-worker default. |
| TestLWCGateWindowSweepCompile | 114.09 | 11.63 | 19/19 | Batch 12 independent bundles per API. Compiler starts fell from 228 to 19. |

Each of the 15 focused tests passed before and after, along with the same 25 subtests in the same order. The table uses paired measurements from one host. Times for families that kept their original code include run-to-run variation. All 498 L10 native rows across both API versions and every report total matched byte-for-byte. The sweep checked all 19 API versions, including the generated JavaScript registration. A separate differential compiled each of the 228 API and bundle combinations individually and in a batch at the same paths. All error strings, diagnostics, manifests and emitted file bytes matched. A separate L19 part 3 pair took 503.82 and 381.45 seconds, with all 180 report lines byte-identical. When a browser limit is set, host memory is unknown or physical memory is below the existing 16 GiB budget, the projects run in their original serial order.

The earlier candidate retained both the original L11 browser schedule and the original Apex snapshot comparison. The regular baselines took 690.99 seconds for API 67 and 654.92 seconds for API 68. The 18-page trial ran API 67 in 347.10 seconds and API 68 in 315.46 seconds, reproducing all 285 native rows and all report totals byte-for-byte for each API. The one-core API 67 race check on the clean baseline took 1,378.89 seconds and produced 12 mismatches. The 18-page trial produced 145 mismatches, including 144 browser navigation timeouts. A 12-page pool that waited for each fixture preparation to respond produced 13 mismatches in 1,227.46 seconds, including two navigation timeouts absent from the baseline. The clean baseline also failed with Go’s default CPU parallelism, taking 1,366.69 seconds and producing 16 mismatches. None of these runs reported a Go data race. Both scheduling changes and the production snapshot optimization were discarded to preserve the failing baseline path.

In the API 67 baseline, the full-org comparison consumed 237.79 seconds of Go CPU. A trial of the field-by-field comparison with the original browser schedule alone took 552.93 seconds and reproduced all 285 rows. A second prototype scoped the comparison to the LWC Apex save decision. On two copies of the full standard catalog, three measured comparisons averaged 1.265 seconds and 240,428,456 bytes per call with the reference path, and 0.343 seconds and 42,623,488 bytes with the wire path. The prototype’s equivalence tests also covered shared references, nil and empty maps, nested field changes, cyclic records and the JSON serialization fallback.

## Discarded experiments

- L04 passed in 84.61 seconds with the original six workers. Twelve workers took 149.55 seconds and introduced browser timeouts. Four workers passed in 98.57 seconds. Both changes were discarded.
- L22 passed in 354.25 seconds with three workers and 163.59 seconds with nine. Five disabled-modal observer messages in the full report changed. A separate trial kept the original three workers through the last modal row and used nine for the remaining rows. The paired baseline passed in 417.45 seconds. The trial took 287.76 seconds and failed four prompt or modal rows. Both ran the same three subtests and emitted 713 report lines. The original worker count was restored. In a separate comparison using the original worker count on both revisions, 26 compiler path fields and one Playwright retry count varied across the 698 report rows. The retry count also varied between two clean-base runs. Row order, expected values and match statuses were identical.
- Each L07 part contains 42 Apex rows on the same page. Two four-second observations per row account for 336 seconds. The API 59 parts took 362.70 and 361.14 seconds, API 67 took 362.54 and 361.25 and API 68 took 362.72 and 360.94. Independent API 68 runs took 363.79 and 362.07 seconds. Every part passed with zero subtests. Even removing all time outside the native windows would save less than 8%.
- L09 part 1 took 365.76 seconds with 7.68 seconds of Go CPU. The whole-package baseline recorded about 360.4 seconds in three browser observers and 5.6 seconds in six compiler processes. Its page maintains cache history across commands and uses captured 4- and 30-second windows for three API versions. The compiler processes accounted for about 1.5% of the combined browser and compiler wall time in the package run.
- L19 part 3 took 522.28 seconds with 11.08 seconds of Go CPU. The ordinary browser projects for the two API versions occupied 201.4 and 171.5 seconds. Their 15-row batches preserve page history, including real DOM and inspector observation windows. The two ordinary projects occupied 372.9 seconds in total, close to the 381.45-second run that overlapped the controls.

The digest of relative LWC source paths, file bytes and project configuration differed for all 20 versioned input trees across L07, L09, L10, L11 and the three L19 browser projects. Across the 20 trees, 85 file instances were LWC bundle files or project configurations. Within each family, eight repeated a relative path and file digest. Six were L11 HTML, bundle metadata or project configuration shared with the original fixture at the same API. The other two were L19 control templates compiled with different API settings. L07, L09 and L10 had zero repeated path-and-content pairs across API versions. No complete versioned project had an identical compile key.

L23 passed at the base in 209.99 seconds on the current host and in 334.02 seconds on the other measured host with zero subtests. Its 706-line report covers 126 browser rows, 100 primary compile rows and one compile control at each of three APIs. Go CPU samples account for 6.54 and 9.39 seconds on the two hosts respectively. The test starts a fresh browser context for each of its 378 browser rows. A three-worker trial passed in 585.06 seconds with the same single top-level test and zero subtests. All browser rows matched. The 18 differing lines in the two full reports contained compiler-reason paths to the checkout or temporary project. The slower three-worker setting was discarded. On the current host, twelve workers passed in 173.98 seconds regularly and 190.90 seconds under the race detector. Both runs reproduced all 378 browser rows, every actual and expected value, every diagnostic and every total. The 18 changed fields in each comparison were compiler-reason paths to the temporary project or checkout. A second clean baseline run also changed temporary compiler paths.

On a four-CPU Cloud allocation, ancillary tools ran during portions of the following two L23 measurements. The exact-base control took 526.93 seconds and emitted all 706 report lines. API 59 matched 222/226 primary rows, API 67 matched 226/226, and API 68 matched 219/226. All 43 rejection diagnostics and all three metadata controls matched. Eight of the eleven primary mismatches contained a ready timeout. The Go process sampled 14.70 CPU seconds during the 526.92-second profile. Its allocation profile attributed 760.74 MiB of 1,140.87 MiB to file reads. The twelve-worker trial took 539.66 seconds and matched 560/678 primary rows. Its report differed on 144 of 706 lines. The twelve-worker default was discarded because it changed the failures on this host. L23 and its shared browser driver use the exact base implementations. The candidate then passed the same test in a quiet slot in 241.45 seconds with six workers. All 678 primary rows, 43 rejection diagnostics and three controls matched. The report contained 706 lines. In a separate exclusive slot on the same host, the exact base with six workers passed in 234.13 seconds. Its 706 lines matched the six-worker candidate after normalizing the temporary directory and checkout prefixes in 18 compiler reasons. Running twelve workers on the same base in the next exclusive slot took 238.04 seconds and introduced one API 67 browser timeout. The trial matched 677/678 primary rows, 43/43 rejection diagnostics and 3/3 controls.

On the same four-CPU host, the base passed all six L07 parts in 358.45–361.62 seconds each, with zero subtests. L04 passed in 186.75 seconds and the original compiler sweep passed all 19 API subtests in 223.52 seconds. These timings came from a partial repeat of the base package and are excluded from the complete package wall times below.

Separate host-default pairs took 365.23 and 355.12 seconds for L09 part 1, and 343.05 and 317.74 seconds for L22. Both retained their original schedules.

On a separate four-CPU host, L07 API 59 part 2 took 370.73 seconds before and 368.35 seconds after. API 67 part 1 took 369.17 and 366.65 seconds and part 2 took 372.96 and 368.44 seconds. All three pairs passed with zero subtests. Each produced 111 report lines on both revisions. The only differences were checkout or temporary-project prefixes in one, three and one compiler diagnostic rows, respectively.

## Verification

| Check | Result |
| --- | --- |
| Full compile package, regular | Both revisions passed all 147 top-level tests and 1,851 subtests with zero skips. Test identities, terminal outcomes, top-level order and each parent’s ordered run and pass events matched. |
| Full compile package, race detector | The uninterrupted candidate run passed the same 1,998 entries with zero skips or race warnings. Command wall time was 11,057.51 seconds. Go reported 10,964.853 seconds. |
| NativeConformance | All 11 compile-package tests and 238 subtests passed. The browser helper, scripts and shard-planner packages had no tests matching this selection. |
| Browser API helper | All 30 tests and subtests passed in each of the regular and race runs. |
| Scripts and shard planner | Both runs passed 2,085 script entries and 61 shard-planner entries. Each reported the existing macOS-only skip for `TestCILocalReleaseLaneMetricsIncludeApexShards`. The scripts package took 403.622 seconds normally and 417.633 seconds under the race detector. |
| Build, formatting and vet | `go build -p 2 ./...` passed. `gofmt -l` reported no changed files requiring formatting. Vet passed on the compile, browser helper, scripts and shard-planner packages. |
| Integration and shard checks | All 36 Node integration entries passed with zero skips. The LWC shard-partition guard and local pre-review check passed. The concurrency inventory records the three existing L19 entry points. |
| Repository guard | `TestPublicReleaseData` reported 38 diagnostics in two release-data files. The clean base produced the same 38 lines in the same order. The independent full guard run passed 3,643 other entries. |

The paired regular package command took 10,716.21 seconds before and 9,458.41 seconds after. Go reported 10,712.007 and 9,453.912 seconds. Within those runs L10 took 570.87 and 227.93 seconds and the sweep took 118.12 and 11.24 seconds. L19 parts 1, 2 and 3 took 482.29, 461.14 and 509.98 seconds at the base and 349.86, 329.38 and 374.77 seconds on the candidate. A separate host-default baseline passed all 1,998 entries in 10,301.35 seconds. Its ordinary candidate run ended at a host interruption during L19 part 3 and is excluded from the paired package times.

All 507 L10 lines, all 540 L19 lines and all 298 lines for each of the three L11 APIs matched the clean regular baseline byte-for-byte in both the regular and the uninterrupted race runs. Across all recorded families in the regular runs, the only differing fields were compiler reasons containing checkout or temporary project paths. The comparison used one-to-one rows in their original order. The native tests themselves used all original expected values and messages.

The four-test focused race comparison passed four top-level tests and 21 subtests on both the base and the candidate. On a separate four-CPU allocation the sweep took 12.84 seconds, L10 took 231.90 seconds, L19 part 3 took 386.94 seconds and L23 took 250.23 seconds. The Linux scripts package also passed independently in 484.748 seconds normally and 507.272 seconds with the race detector.

### Interrupted race runs and baseline failures

One four-CPU run ended during L11 API 68. Its API 59 and API 67 tests took 1,403.50 and 1,365.82 seconds and matched 276/285 and 256/285 primary rows. Both passed all 72 compile and metadata rows and all 32 rejection diagnostics. A clean-base API 59 race control on that allocation took 1,615.40 seconds, matched 215/285 primary rows and passed all 32 rejection diagnostics. Three failing browser rows recurred in both runs. The same clean-base command took 1,424.35 and 1,599.47 seconds for APIs 67 and 68. They matched 158/285 and 150/285 primary rows respectively. Each passed all 72 compile and metadata rows and all 32 rejection diagnostics. All three clean-base controls emitted zero data-race warnings. The partial run emitted zero Go race warnings. The separate clean-base API 67 failures and discarded scheduling experiments are recorded above.

The timing host’s local race run completed 113 top-level tests and 1,738 subtests before the workspace restarted during API 59. The uninterrupted result in the verification table comes from the same candidate source on a separate host.

## Retained changes on the current integration base

The resumed branch merged integration base `52f94eacf4a1f11157ae78ca13367deae4ae75e3`. The candidate code is `21fcdac9fe3bfc8a5a09846d8817fb5822a76ab8`. Both checkouts use the same four-CPU Linux allocation, Go 1.27.4, CGO, one Go runtime processor, Playwright 1.60.0 and system Chromium 156.0.8078.79. The measurements above used the earlier base.

### Local verification

| Check | Result |
| --- | --- |
| Changed Go files | Formatted |
| Repository build | Passed |
| Touched-package vet | Passed |
| Browser helper and shard planner | Passed (91 passed, 0 failed, 0 skipped) |
| Race run for browser helper and shard planner | Passed (91 passed, 0 failed, 0 skipped) |
| Repository guard | Passed (3644 passed, 0 failed, 0 skipped) |
| NativeConformance selection | Passed (249 passed, 0 failed, 0 skipped) |

### Fresh-process profiles

The base and candidate ran each listed test serially with an exact-name filter, JSON events, CPU and allocation profiles, disabled test caching and no test timeout. Subtest counts include every terminal outcome. Identity comparisons include the top-level test.

| Test | Before s | After s | Subtests before/after | Outcomes before/after | Technique |
| --- | ---: | ---: | ---: | --- | --- |
| TestLWCGateWindowSweepCompile | 124.81 | 13.74 | 19/19 | pass/pass, identical terminal sets | Batch the 12 bundles at each API. |
| TestL10SalesforceConformance | 570.27 | 228.72 | 1/1 | pass/pass, identical terminal sets | Schedule each read on the next available page. |
| TestL19SalesforceConformancePart3of3 | 507.53 | 378.24 | 1/1 | pass/pass, identical terminal sets | Overlap isolated ordinary and control projects. |
| TestL04SalesforceConformance | 88.05 | 90.15 | 0/0 | pass/pass, identical terminal sets | Original harness. |
| TestL09SalesforceConformancePart1of2 | 363.88 | 364.14 | 1/1 | pass/pass, identical terminal sets | Original harness. |
| TestL22SalesforceConformance | 340.91 | 341.53 | 3/3 | pass/pass, identical terminal sets | Original harness. |
| TestL23SalesforceConformance | 256.12 | 261.76 | 0/0 | pass/pass, identical terminal sets | Original harness. |
| TestL11SalesforceConformanceAPI67 | 599.63 | 592.77 | 0/0 | pass/pass, identical terminal sets | Original harness. |
| TestL11SalesforceConformanceAPI68 | 599.39 | 603.73 | 0/0 | pass/pass, identical terminal sets | Original harness. |
| TestL07SalesforceConformanceAPI59Part1of2 | 363.83 | 363.57 | 0/0 | pass/pass, identical terminal sets | Original harness. |
| TestL07SalesforceConformanceAPI59Part2of2 | 363.33 | 364.19 | 0/0 | pass/pass, identical terminal sets | Original harness. |
| TestL07SalesforceConformanceAPI67Part1of2 | 365.24 | 363.04 | 0/0 | pass/pass, identical terminal sets | Original harness. |
| TestL07SalesforceConformanceAPI67Part2of2 | 363.80 | 362.48 | 0/0 | pass/pass, identical terminal sets | Original harness. |
| TestL07SalesforceConformanceAPI68Part1of2 | 363.73 | 363.25 | 0/0 | pass/pass, identical terminal sets | Original harness. |
| TestL07SalesforceConformanceAPI68Part2of2 | 362.05 | 360.64 | 0/0 | pass/pass, identical terminal sets | Original harness. |

package-base took 11,206.32 seconds. Exit status 0. Terminal outcomes included 1998 passes, 0 failures and 0 skips.

package-candidate took 10,059.61 seconds. Exit status 0. Terminal outcomes included 1998 passes, 0 failures and 0 skips.

### L11 race controls on the current integration base

These local race runs used the same native rows and original deadlines. The base and six-page controls ran in individual processes. The eighteen-page observations came from the unsharded combined candidate. Each API compared 285 primary rows and all 32 rejection diagnostics.

| API | Integration base, six pages | Combined candidate, eighteen pages | Combined candidate, six pages |
| --- | --- | --- | --- |
| 59 | 255/285 matched in 1,371.65 s | 102/285 matched in 229.57 s | 265/285 matched in 1,215.42 s |

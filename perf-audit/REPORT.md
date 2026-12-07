# Glade wall-time audit

Base commit `90169b7e16a90d75becb907250a8f8d1fc0f95ea`. Measurements use Linux/amd64, Go 1.27.4, CGO enabled, a four-CPU cgroup and a 16 GiB memory limit. The root-module baseline and focused Go runs used `GOMAXPROCS=1` and `-p 1`. The matched project benchmark used one pinned CPU while the module baseline ran on the host. The cgroup throttle counters were identical before and after the benchmark. Component deltas apply to their named workloads. Estimates for unprototyped changes are labeled as such. The ranks prioritize the repeatable wall time on the relevant path and the quality of the evidence.

## Ranked work

| Rank | Area | File and line | Measured cost | Expected saving per run and confidence | Effort | Salesforce and test risk | Evidence command |
|---:|---|---|---|---|:---:|---|---|
| 1 | Project source selection | `internal/project/project.go:536,561,957` | 91.08 ms load and 45.25 ms selection, 80 roots and 1,600 classes | 76.71 ms/load and 43.31 ms/selection on that workload, high | S | Low. Same resolver, precedence, diagnostics and traversal | `go test -p 1 -run '^$' -bench '^BenchmarkAudit' -benchmem -count=10 ./internal/project`, then `benchstat` |
| 2 | Go build and test graph | `go.mod:3,49`, `internal/project/forceignore_load_test.go:11` | 195.28 s first module build, 10.32 s warm. 105.29 s gap before the 6.56 s project test | 184.96 s observed first-to-warm build difference. Removal of test variant rebuilds remains unmeasured | M/L | Low for cache restoration. High for test-boundary edits | `go build -p 1 -debug-actiongraph="$graph" ./...`, `go list -deps -test ./...` |
| 3 | Repoguard tracked inventory | `internal/repoguard/repo_standards_test.go:960,996` | Shared scan 118.95 s cold, 7.85 s warm with identical findings | 111.10 s when the existing cache is warm, high for the observed checkout | S/M | Low for restoring the existing cache. High for changing keys or matching | `go test -p 1 -count=1 -json ./internal/repoguard -run '^TestPublic(Campaign\|Release)Data$'` |
| 4 | Native replay setup | `internal/apextest/runner_test.go:10858`, `internal/apextest/absent_org_wide_email_native_conformance_test.go:156` | 49.09 s for the largest completed Apex replay in the baseline. Four email replay tests total 29.57 s | Under 29.57 s for the email family, with the reuse fraction unmeasured. Low | M/L | High. Preserve API, route, isolated state and every outcome | `go test -p 1 -json -count=1 ./internal/apextest -run '^TestAbsentOrgWideEmail'` |
| 5 | Local CI test binaries | `scripts/ci_local_all.py:297,308`, `scripts/ci-go-test.sh:1469,1488` | 5.88 s Glade CLI test link, 215 MB binary. Direct list 0.01 s | Up to 5.88 s per actually avoided warm-input relink, before hash and wrapper costs. Medium-low | M | Medium. Keep package discovery, selection, execution and summaries | `go test -p 1 -c -debug-actiongraph="$graph" -o "$binary" ./internal/gladecli` |
| 6 | Startup, incremental index and deploy | `internal/gladecli/server_command.go:129,158`, `internal/typesys/symbols.go:1504`, `internal/server/source_metadata.go:403` | 0.867 s server ready, 6.82 ms per 100-source index, 194.69 ms for metadata with 1,000 objects and one view | 6.82 ms per avoided index on its fixture. One view adds 169.21 ms on the generated metadata fixture, upper bound only. Medium-low | M/L | High. Preserve source ownership, schema authority and error order | `go test -p 1 ./internal/typesys -run '^$' -bench '^BenchmarkBuildIndex$'`, deploy tests below |
| 7 | Release SBOM inventory | `scripts/release-bundle.py:111,119`, `scripts/release-build.sh:520` | 1.365 s representative gzip inventory and late license lookup | 0.553 s per measured archive scan, 40.5%. Medium | M | High for arbitrary license references and failure precedence | `python3 scripts/release-bundle.py sbom "$archive" "$sbom" --source-root .`, profile archive-member collection |
| 8 | Release transport ZIP | `.github/workflows/release.yml:185,300` | 1.213 s wrapping a 51 MB compressed archive | 1.174 s on local compression, 96.8%. Hosted transfer unknown. Medium | S | Medium. Intermediate ZIP changes and published bytes must remain identical | `python3 -m timeit` with `zipfile.ZIP_DEFLATED` and `zipfile.ZIP_STORED` on the same tar.gz |
| 9 | Release SHA-256 | `scripts/release-build.sh:196,359,415` | 0.643 s per 186 MB hash using shasum | 0.519 s per measured hash, 80.7%. Medium for smaller release archives | S | Medium. Keep exact sidecar bytes, errors and checks | `shasum -a 256 ./FILE` versus `hashlib.file_digest` on FILE, compare sidecars |
| 10 | Leak-scan process launches | `scripts/leak-scan-expand-gzip.py:113,144` | 344.7 ms for a 100-gzip-file synthetic range | 253.4 ms per archive-heavy range, 73.5%. Medium | M | High. Keep all fail-closed scanning and identical findings | `bash scripts/leak-scan.sh --range "$base..$head"`, per-blob versus batched Git reader |

### 1. Project source selection

Build the existing namespace resolver once in each selection or warning traversal. Each file still resolves through the original ancestor lookup and each traversal retains its original input order. A resolver dies at the end of the traversal, so there is no cross-project, cross-generation or disk cache. The initial change retained per-file resolution for Windows and unclean root spellings because different roots can normalize to the same lookup key. The package winner and warnings continue to use the existing comparison and ordering rules.

Balanced base/candidate/candidate/base runs, 10 samples per revision. Values are benchstat medians.

| Workload | Base | Candidate | Wall-time change |
|---|---:|---:|---:|
| Select 240 files, flat | 76.79 µs | 77.88 µs | Within noise, p=0.579 |
| Select 240 files, one nested namespace | 556.9 µs | 301.3 µs | −45.90% |
| Select 240 files, 12 nested namespaces | 1.429 ms | 0.317 ms | −77.80% |
| Select 1,600 files, 80 nested namespaces | 45.25 ms | 1.95 ms | −95.70% |
| Load 240 files, flat | 1.028 ms | 1.059 ms | Within noise, p=0.089 |
| Load 240 files, one nested namespace | 1.983 ms | 1.553 ms | −21.69%, p=0.001 |
| Load 240 files, 12 nested namespaces | 3.877 ms | 1.992 ms | −48.63% |
| Load 1,600 files, 80 nested namespaces | 91.08 ms | 14.37 ms | −84.22% |

The other nested cases have p<0.001. The 80-root load fell from 27.99 MiB to 2.86 MiB allocated per call. Flat allocation counts and bytes matched within the measured variation. The first prototype was discarded after it added a flat-path allocation. The 80-root selection allocation profile attributed 97.5% of sampled bytes to building the resolver on the base and 1.0% on the candidate. CPU profiles show repeated root cleaning and map initialization on the base. The candidate still performs existing path lookups. Results describe generated Linux projects, with the largest project intended to expose scaling.

For the exact candidate sources, `gofmt -l` reported zero files, `go vet -p 1 ./internal/project` passed, and both `go test -p 1 -count=1 ./internal/project` and `go test -p 1 -count=1 -race ./internal/project` passed all 941 test and subtest results. The package pass sequence matched for all 195 top-level tests. Four groups iterate Go maps and retain the same members with the existing nondeterministic subtest order. The focused `NativeConformance|TestLoadPreservesNativeDuplicateApexClassCases|TestLoadNativeDuplicateClassWinnerWarningsByRoute` run passed 45 test and subtest results. The initial checks used a Go overlay against the exact baseline checkout so the whole-module timing kept its original tree.

The same formatting, vet, normal, race and NativeConformance commands passed again on the staged source without overlays.

#### Fold22 sibling namespace roots

On Linux/amd64 with Go 1.27.4, CGO enabled and `GOMAXPROCS=1`, the unchanged inner body of `TestProjectSymbolFilesWithManySiblingProjects` took 46.673 s wall time on fold22 (`1f2a16b1a2`) and 0.705 s with the shared lookup. Both runs used a fresh directory in `GLADE_TEST_SYMBOL_NAMESPACE_ROOT` and collected a CPU profile. Both indexed all 4,096 classes in the nested empty namespace.

Of 46.45 s of sampled baseline CPU time, 43.18 s (93.0%) went into building the namespace resolver. `projectSymbolFiles` calls `SelectedApexFiles`, whose two passes built the 30,002-root index 8,192 times. Root cleaning accounted for 17.86 s. Selection now indexes the roots once per traversal and walks only each path's ancestors. Windows and unclean spellings also use the index. Equal-length aliases can still yield any of their tied namespaces on a per-file selection lookup.

The focused `BenchmarkAuditSelectedApexFiles/roots-80` compared 1,600 classes on the same host. Benchstat medians from ten samples per revision (five per run, base/candidate/candidate/base, 200 ms benchtime) were 51.142 ms versus 2.261 ms per selection (−95.58%, p<0.001). Memory fell from 17,508 to 364 KiB per selection, and allocations fell from 22,421 to 6,427.

### 2. Full Go build and test setup

On this host the first `go build -p 1 ./...` completed in 195.28 s (172.55 s user, 18.74 s system) with a cold default Go cache and dependency downloads. The 2.32 s `go list -deps -test` observed 688 entries including test variants. Six libraries have active cgo translation units, including Go's runtime/cgo, net and os/user, the tree-sitter bindings, go-pointer and the Apex parser. The generated Apex parser C source is 7.4 MiB.

The root graph has 81 packages. Directing the same warm build to an action graph took 10.32 s, including a 6.66 s Glade link. The first build had no matching default build cache and included module download time. The difference is an observed first-to-warm range, with cache setup and transfer left to measure on actual workers. The parser-only cold-cache build took 23.34 s. Go traced 9.26 s in cgo actions, including 5.65 s for the tree-sitter binding C unit and 0.70 s for the vendored Apex parser C unit. Reproduce with an empty `GOCACHE` and `go build -p 1 -debug-actiongraph="$graph" github.com/glade-sh/apex-parser`.

The plain module test had an 83.53 s gap before Apex runner tests and a 105.29 s gap before project tests. These are tool/build gaps including compilation, vet and linkage. The project external forceignore test imports the Apex runner and typesys. Go listed 25 variants for the project test binary, including project, typesys, VM and the Apex runner. Storage listed 21 variants and SOQL listed 17. Trace the same packages with `go test -p 1 -c -debug-actiongraph="$graph"` on a cold test cache before changing a dependency boundary. Require the same fixture and CLI assertions, plus test registration and verdict order.

The warm, build-only scheduler sweep on the same two eligible CPUs used three samples per setting. The median was 7.44 s at `-p 1` and `GOMAXPROCS=1`, 6.60 s at `-p 2` and `GOMAXPROCS=1`, and 6.32 s at `-p 2` and `GOMAXPROCS=2`. The largest observed difference was 1.12 s (15.1%) in this warm run. The module test and lane scheduler settings stayed serial.

Both direct test-binary `-test.list '^Test'` probes, Glade CLI and Apex runner, took 0.01 s. These probe setup and enumeration after linking. They do not measure fixture creation during test execution.

Plan a cache experiment at one exact revision. Prewarm a digest-keyed Go cache using the actual Go toolchain, target OS and architecture, C compiler, cgo flags and trimpath mode, then run the full unchanged build and suite on a fresh checkout. For build-only scheduler experiments, use isolated cache copies and compare `-p 1`, `-p 2` and the host CPU quota. Keep the campaign test mode serial. Align build, test, vet and release Go flags only where their artifact contracts are already equivalent. Keep the existing separate no-cgo nested-parser proof.

### 3. Repoguard cold and warm scans

The shared scan reported the same four redacted findings when cold and warm. Its first test elapsed fell from 118.95 s to 7.85 s (111.10 s, 93.4%). Both invocations still failed the same two public-data tests on the baseline. The full repoguard package took 152.91 s on the baseline, including its other checks.

The two public-data predicates already share one decoded inventory, and the findings cache is keyed by blob identity, scan rules and Go version. Preserve the complete tracked-file snapshot, path-specific findings, decoded member limits, ordering and failure behavior. The opportunity on repeated jobs is to restore the existing Go cache before running repoguard and measure the cache-hit path on the same tree. For cold starts profile the existing catalog benchmark and the full tracked-file scan separately. Compare full redacted finding records for cold and warm runs, including failure cases, before changing worker or cache configuration.

### 4. Conformance replay setup

`internal/apextest/runner_test.go:10858` assembles the project, schema and type index for a fixture. Family-local helpers already cache indexes and org templates. Use the CPU/alloc profiles and test timings to find a single family rebuilding an identical fixture. Count setup versus actual invocations, compare complete reports and native rows, and share only immutable exact-input artifacts within that family. Preserve isolated org state and every branch that checks invalidation, packaging or behavior before and after edits.

Seven native CLI tests also build the same `../../cmd/glade` target. Time warm `go build -o "$auditTmp/glade" ../../cmd/glade` from `internal/apextest` separately from replay. An optional process-local executable can be examined only for callers with the same Go inputs. Preserve build failures as test failures, all CLI child processes and their project and environment isolation. Measure independent test process runs so repeated iterations of one process cannot exaggerate the gain.

The strongest measured replay setup opportunities are `TestAPI68NativeCaptureConformance` at 49.09 s and the four absent-email tests at 29.57 s combined. The latter rebuild input roots, indexes, orgs and execution helpers in repeated rows. Separately, the standard 1,000-method suite took 0.466 s without class setup and 1.787 s with setup. The existing 64-test cold runtime benchmark took 0.357 s and 122.6 MB allocated per run. The combined allocation profile points to frozen-org cloning, VM setup and gob as distinct stages. The CPU profile is led by system calls at 6.0% flat and GC object scans at 4.7%. Use the existing code-path optimizations as the starting point. Profile one replay alone before attributing any fraction of its 29.57 s to setup. Run `go test -p 1 -run '^$' -bench '^(BenchmarkRunTestSuite|BenchmarkExactDigestColdProjectRun)$' -cpuprofile "$cpu" -memprofile "$mem" ./internal/apextest` for the suite control.

### 5. Local CI executable reuse

`ci-local-all` shares precompiled binaries for four suites, while the Glade CLI and VM shards use the normal Go test command. Use the existing binary producer as the control. Time each affected shard's discovery and execution wrapper with the same test registry, JSON verdicts, selection order, per-test flags and fresh execution count. Include each checksum verification and cache-warm invocation in the comparison. Common testlog and shard-planner tooling can also be reused after proving that the package-lane inventory guard still runs before discovery. The current generic test planner override bypasses that guard.

The guarded host runner delegates to the product local-release lane or its precompiled test path. The product local-release wrapper defaults to serial lanes. Maintain its resource bounds and test coverage. The local mapping and shard inventory checks passed in about 0.05 s each and reported 43 shards across six package groups. Time the provisioning steps with pinned locks both cold and warm before considering overlapping independent Node installs. The release-check script serializes site, Go and smoke checks. A future overlap must use isolated outputs and preserve diagnostic order and the stopping behavior. There is no tracked Makefile in this revision.

### 6. Startup, incremental indexing, and deploy

The no-database server path can index the same project during org initialization and again when installing the server index. The source-metadata path can add a separate project load. Validate reuse with a request-local project generation and retain error precedence and fallback behavior. The incremental type-index path also scans every owner's selected Apex inventory for each path in a change batch. Profile 1, 20 and 100 edits against the same large project, keeping canonical-path ambiguity, ancestor-package rules and the full-rebuild fallback. Compare the complete diagnostics and published generations.

On a generated 100-class, ten-test API 67 project, the actual CLI check took 0.743 s on the first invocation and 0.238 s median on the next four. The test command took 1.359 s first and 1.134 s median on the next four. The ten Apex assertions passed in every invocation. Fresh no-database server processes reached a loopback listener in 0.867 s median over five runs. The existing 100-source type-index benchmark took 6.82 ms per index and 1.51 MB allocated. CPU attributed 25.4% flat to cgo calls and 18.4% to Linux system calls. The measured parser/index substage gives a scale for removing one repeated index, with the effect on actual server readiness left to measure on a larger project.

#### Deploy and validate metadata

When a list view exists, source-metadata loading builds a full schema and converts each describe entry to a storage definition. Stage timings should isolate input load, schema assembly and list-view checks. Compare request-local reuse of the same loaded schema or lazily memoized conversions by object. Preserve native API-version decisions, inline and managed fields, custom text shapes, relationship paths, earliest metadata errors and check-only side effects. Retain the original deploy and validate tests and compare ordered errors.

The three existing tests `TestMetadataRESTDeployJobLifecycleValidatesLocalMetadata`, `TestListViewColumnNativeAdmission` and `TestListViewColumnsResolveInlineSchema` passed 43 combined test and subtest results in 0.166 s. Run those tests with `go test -p 1 -count=1 -json ./internal/server -run 'TestMetadataRESTDeployJobLifecycleValidatesLocalMetadata|TestListViewColumnNativeAdmission|TestListViewColumnsResolveInlineSchema'`. The named list-view tests cost 0.070 s and 0.060 s on the existing small fixtures. To measure the candidate, add a generated project with many unrelated objects and one list view to a temporary harness and time the current and request-scoped schema paths with the same captured columns and errors.

Ten samples per shape used the inline object and view XML from `internal/server/lightning_lists_test.go:268`, duplicated under unique object names with one view pointing at the first object. `server.NewSourceMetadataFromProject` with one view cost 0.304 ms for one object, 47.42 ms for 250 and 194.69 ms for 1,000. The no-view control cost 0.090 ms, 6.04 ms and 25.48 ms respectively. At 1,000 objects the view added 169.21 ms and 77.13 MB allocated over the control. The full describe registry accounted for 48.6% of CPU samples cumulatively, and object-definition conversion for 12.9%. These inputs establish a scaling cost, with no equivalent-output speedup measured. To estimate obtainable savings, retain schema parsing and diagnostics and prototype request-local reuse of the registry before limiting definition conversion to referenced objects. Validate every native view row and complete ordered errors on both generated and existing fixtures.

### 7. Release archive SBOM

The gzip inventory walks the archive then seeks backward to attach license contents. One platform-shaped 51 MB archive with the existing Cloud CLI and checked-in SLDS tree measured 1.365 s to 0.812 s for archive inventory plus the actual SLDS license lookup (`n=10`, 40.5%). The prototype captured that specific license on the forward pass and matched all collected bytes. A production change needs arbitrary file references, duplicate member rejection, path safety, malformed-input failure order and byte-identical CycloneDX and license attachment output. The release builder and matrix job separately inventory the packaged artifact before and after providing the Go SBOM. Measure the full jobs and explore reuse of validated archive evidence while keeping both verification boundaries.

### 8. Release transport wrapping

Ten paired local runs wrapping the 51 MB gzip archive in ZIP measured 1.213 s for normal compression and 0.039 s for storage, a 1.174 s CPU-side wall reduction. Wrapper size increased 0.44 MB (0.87%). Every extracted name and digest matched. Compare real transfer and extraction wall time before choosing stored wrapping for the shared payload and per-platform artifact stages. Keep the public release archives byte-identical and preserve every hash, manifest and signature guard.

### 9. Release hashing

On a 186,328,776-byte existing CLI fixture, `shasum -a 256 ./FILE` took 0.643 s versus 0.124 s for Python/OpenSSL SHA-256 (`n=10`, 80.7%). Sidecar bytes matched in every pair. Scope a prototype to single-file producer hashes, using the repo's minimum Python version and matching filename, read-error, manifest and ordering behavior. Keep uploaded and downloaded asset verification, both channel probes with isolated install roots, and the tests for checksum names and Unicode normalization.

The four-host native CGO release matrix already runs in parallel. A five-sample Linux fixture measured 5.096 s for GNU tar + gzip, 2.062 s for extraction, 0.679 s for archive-layout validation and 0.134 s for manifest verification of the root and mirrored copies. The fixture excludes toolchain installation, Node payload and network time. Keep deterministic packaging and separate input, package and published checks. `scripts/release-preflight.sh:11` makes two independent exact-commit authority requests. Measure their local request spans with existing approved credentials and report aggregate time. Running both concurrently is a possible follow-up if diagnostics and exit status are replayed in the same order.

### 10. Leak-scan process launches

A synthetic 100-gzip-path range with 976,000 expanded bytes and one reviewed binary took 344.7 ms to 91.3 ms (`n=12`, 73.5%). A text-only range was unchanged within noise, and a failing fixture took 44.1 ms to 36.9 ms. Exit, stdout and stderr matched for each pair. The repository's current single-commit range took 0.09 s, and the last ten commits took 3.656 s. A lazy Git batch reader should maintain original blob identities, bounds, ordering, per-commit isolation, denylist and all fail-closed behavior. Add malformed batch framing and supported Git version tests before swapping the subprocess path. The 0.25 s saving applies to a release-like binary diff.

## Gate and setup notes

- `scripts/ci-gofmt.sh` took 8.438 s over 8,635 Go files. It intentionally formats the tracked tree. Five passes hashing all 70.1 MB of tracked Go inputs plus the formatter identity took a median 0.182 s. This is a cache-hit input cost, with no formatter work or equivalence claim. A content-addressed audit would have to preserve exact failure output for renames, untracked inputs used by checks, version changes, interrupted writes and malformed files. Go vet already shares successful trimpath results and separately produces untrimmed diagnostics on failure.
- `npm run verify --prefix site` passed in 0.94 s and the release-license audit passed in 0.070 s. The site local CI entry runs that same check under both npm test and npm build. The dedicated site release check already runs verify, unit and build once and compares the source tree before and after. A copy-on-write probe against the site fixture changed median copy time from 63.13 ms to 62.77 ms (`n=10`). Drop the copy change.
- The machine has Node 24 while local CI requires Node 22, and its Node dependencies, actionlint and CodeQL CLI were absent. Standalone component timings therefore use the exact named command or a labeled fixture. Full CI, release and Salesforce authority comparisons require the corresponding provisioned host.
- Across tracked Go tests there are 19,189 conventional `Test*(t *testing.T)` declarations, 733 `.Parallel()` call sites and 6,493 `.TempDir()` call sites. The sema package accounts for 646 parallel sites. Parallel branches around process environment, current directory, global caches, temporary homes or native replay require separate isolation proof. Keep existing order.
- The larger `TestMain` paths already own test selection, isolated CLI environments and runtime-cache cleanup. Common fresh fixture roots intentionally disable low-hit disk cache in Apex tests. The 65.14 s `TestIndependentConsumerDeadlineStartsAfterReadiness` run contains deliberate 45 s and 20 s delays at `internal/testutil/toolchaininstall/process_shared_deadline_test.go:20,27`. It proves a real process deadline starts after readiness. Timing-sensitive deadline, signal and polling paths must continue to exercise the same predicate and deadlines. Treat fixed waits or subprocess readiness as change candidates only after measuring the time directly and proving equivalent observation. Read-only golden inputs and temp-root reuse warrant an allocation/IO attribution first, and cache-invalidation tests need isolated roots.
- Smoke-runtime checks a built executable. Distribution smoke validates a built archive, manifest, installer and executable. Measure overlapping work at their boundary and retain both validations and actual output order. Site preview readiness and backend deadline polls are separate assertions.

## Whole-module timing

The unchanged baseline `go test -p 1 -count=1 -json ./...` exited 1 in 6301.66 s (105.0 min). The root module reported 81 terminal package outcomes, with 62 passes, 15 failures and 4 no-test entries. Their Go elapsed values sum to 5553.38 s. The remaining 748.28 s covers package graph work, compile, vet, link and runner overhead.

Go's 10-minute default package timeout fired in `internal/apextest`, `internal/gladecli`, `internal/sema`, `internal/server`, `internal/visualforce`, `internal/vm`. The other failing packages were `internal/lwc`, `internal/lwc/compile`, `internal/lwcbrowser`, `internal/pluginhost`, `internal/repoguard`, `internal/startupcache`, `internal/storage`, `internal/typesys`, `scripts`. Several LWC and browser checks reported missing Node packages or browser assets. Repoguard reported the same baseline findings on the cold and warm scan. There were also failures outside those categories, including plugin descendant cleanup. The run is a baseline timing observation and exits nonzero. Timed-out packages have partial test timings, and the rankings cover completed events only. Root-module testing leaves the nested Apex parser module and external Node/browser suites to their existing lanes.

### Slowest 30 packages

| Package | Go elapsed (s) | Result |
|---|---|---|
| `internal/server` | 600.158 | fail |
| `internal/gladecli` | 600.119 | fail |
| `internal/vm` | 600.100 | fail |
| `internal/apextest` | 600.094 | fail |
| `internal/visualforce` | 600.063 | fail |
| `internal/sema` | 600.048 | fail |
| `internal/storage` | 585.852 | fail |
| `scripts` | 429.644 | fail |
| `internal/testutil/toolchaininstall` | 165.625 | pass |
| `internal/repoguard` | 152.908 | fail |
| `internal/playground` | 106.066 | pass |
| `internal/dml` | 86.149 | pass |
| `internal/gladehome` | 72.992 | pass |
| `cmd/glade` | 63.594 | pass |
| `internal/lsp` | 58.540 | pass |
| `internal/testdaemon` | 57.924 | pass |
| `internal/typesys` | 45.313 | fail |
| `internal/soql` | 34.228 | pass |
| `internal/pluginhost` | 33.963 | fail |
| `internal/profile` | 11.118 | pass |
| `internal/lwc/compile` | 7.175 | fail |
| `internal/automation` | 6.636 | pass |
| `internal/project` | 6.559 | pass |
| `internal/watch` | 6.223 | pass |
| `internal/apexast` | 3.621 | pass |
| `internal/lwcbrowser` | 2.785 | fail |
| `internal/resource` | 2.526 | pass |
| `internal/semanticcache` | 1.610 | pass |
| `internal/tui` | 1.550 | pass |
| `internal/startupcache` | 1.179 | fail |

### Slowest 30 top-level tests

| Package | Test | Go elapsed (s) | Result |
|---|---|---|---|
| `internal/visualforce` | `TestV05SalesforceConformance` | 162.52 | pass |
| `scripts` | `TestCILocalAll` | 145.24 | fail |
| `internal/vm` | `TestCase174DirectUserRecordAccessNative` | 132.34 | pass |
| `internal/repoguard` | `TestPublicCampaignData` | 118.95 | fail |
| `internal/sema` | `TestIncrementalAnalysisEqualsFullAnalysis` | 113.18 | pass |
| `internal/sema` | `TestMethodBodyDiagnosticsIdenticalAcrossWorkerCounts` | 95.47 | pass |
| `internal/server` | `TestFuzzySurnameSubstitutionHostRoutes` | 79.46 | pass |
| `internal/storage` | `TestSpreadOwedObjectNamesMatchCompletedSpread` | 65.62 | pass |
| `internal/testutil/toolchaininstall` | `TestIndependentConsumerDeadlineStartsAfterReadiness` | 65.14 | pass |
| `internal/testutil/toolchaininstall` | `TestPendingIndependentConsumerDeadline` | 64.22 | pass |
| `internal/visualforce` | `TestV07SalesforceConformance` | 62.17 | pass |
| `internal/vm` | `TestChildRelationshipFilterCoversEagerOrgs` | 57.99 | pass |
| `internal/server` | `TestRESTMalformedRequestsNeverPanic` | 56.59 | pass |
| `internal/visualforce` | `TestV06SalesforceConformance` | 53.69 | pass |
| `internal/apextest` | `TestAPI68NativeCaptureConformance` | 49.09 | pass |
| `internal/visualforce` | `TestV03SalesforceConformance` | 48.86 | pass |
| `internal/gladecli` | `TestContentVersionPublishLocationNativeConformance` | 46.73 | pass |
| `internal/sema` | `TestAnalyzeDiagnosticsIdenticalAcrossGOMAXPROCS` | 44.24 | pass |
| `internal/sema` | `TestCapi2FeatureGatedServices` | 42.41 | pass |
| `internal/storage` | `TestStandardFieldPolicyNativePersistedRefreshRoutes` | 41.84 | pass |
| `internal/storage` | `TestSpreadBudgetRaceMatchesEager` | 40.59 | pass |
| `internal/sema` | `TestSpeculativeBodiesLeaveTheSerialViewHistory` | 39.45 | pass |
| `internal/visualforce` | `TestV04SalesforceConformance` | 38.32 | pass |
| `internal/sema` | `TestUnresolvedAssignmentsNeverReachTheSerialFallback` | 37.71 | pass |
| `internal/sema` | `TestPlatformGateSemanticDifferential` | 35.51 | pass |
| `internal/server` | `TestApprovalLockedGrantHostRoutes` | 33.90 | pass |
| `internal/storage` | `TestSpreadTemplatePurityAcrossEviction` | 30.73 | pass |
| `internal/typesys` | `TestProjectSymbolFilesWithManySiblingProjects` | 30.08 | fail |
| `internal/pluginhost` | `TestLoadManifestFromExecutableCancellationHeldDescendant` | 30.01 | fail |
| `internal/gladecli` | `TestExecCommittedAsyncNativeConformance` | 29.52 | pass |

## Reproduction

For the project comparison, copy `internal/project/source_selection_benchmark_test.go` to a detached checkout of the base. Build the same package test binary in each checkout with `CGO_ENABLED=1 GOMAXPROCS=1 go test -p 1 -c -o "$binary" ./internal/project`. From each package directory run the binary with `-test.run '^$' -test.bench '^BenchmarkAudit' -test.benchmem -test.benchtime=100ms -test.count=5` in base, candidate, candidate, base order. Combine the output per revision for `benchstat before.txt after.txt`. Pass `-test.cpuprofile` and `-test.memprofile` to profile the same benchmark. Use `go tool pprof -top` and `go tool pprof -top -alloc_space` to read the two profiles.

For the module tables run `CGO_ENABLED=1 GOMAXPROCS=1 go test -p 1 -count=1 -json ./... > go-test.json`. Sort terminal events by `Elapsed`. Package rows have no `Test` key and top-level test rows have no slash in their `Test` key. The repo's longer lane run uses `scripts/ci-go-test.sh local-release` and its own existing prerequisites and deadlines.

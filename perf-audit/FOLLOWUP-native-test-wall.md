# Native Apex test wall time

The prepared-index profiles below used runtime `dca11110b217e7dd2a02bc3f2fb3b661802ddf6c`. Its prepared child relationship index reduced the remaining below-target family, `TestLazyStandardSpreadParityFeaturesDescribe2`, from 658.219 to 212.705 seconds against the pinned base (3.09× on the same CPU pair). Both revisions passed the same eager/lazy comparison. The matched profiles on the final runtime are reported below.

Across the 18 named families, the prepared-index profile host measured 1,653.409 seconds on the pinned base and 385.517 seconds across all 33 updated groups. All 1,634 original subtests passed on both revisions. The longest independently schedulable group in every family was at least twice as fast on that host. Summing all groups gave a twofold gain for 11 of 18 families. CDC coalescing took 39.444 seconds summed across its four groups against 38.734 seconds on the base. Its longest group took 10.407 seconds. Six families measured below 2× in another sweep. Adjacent rechecks on a second host reached 2× in all six, including a 2.03× median across three ChangeEventGrid pairs. [Per-family measurements and techniques](#named-profiles-with-the-prepared-child-relationship-index) · [Cross-host rechecks](#adjacent-rechecks-of-below-target-measurements)

The integration host completed the full pinned Apex control in 89,000.525 package seconds. It ran 4,115 parents and 227,563 subtests. Its complete VM control took 17,058.848 package seconds. The tables below identify which runtime each candidate used. [Control counts and earlier package results](#unsharded-integration-host-results) · [Prepared-index package results](#package-results-on-the-prepared-index-revision)

## Eight-shard release verification

Each checkout ran `GLADE_APEXTEST_SHARD=$i/8 go test -json -p 2 -count=1 -timeout=0 -run "$pattern" ./internal/apextest` for indices 0 through 7. The anchored pattern selected the 33 parents with new or updated duration weights. Each process partitioned its own full registry before applying the filter. The table gives elapsed command seconds on one Linux CPU with Go 1.27.4, CGO, `GOMAXPROCS=1`, and a warm build cache. Shards ran serially. All three checkouts passed the same 1,634 subtests and matched the recorded normalized digest. The starting and revised branches also matched on every shard's exact test names and outcomes.

| Checkout | 0 | 1 | 2 | 3 | 4 | 5 | 6 | 7 |
|---|---:|---:|---:|---:|---:|---:|---:|---:|
| Merge base `9326426a6` (18 parents) | 125.540 | 192.348 | 331.832 | 94.680 | 5.209 | 227.594 | 82.688 | 82.336 |
| Start `ecfb9c8a0` (33 parents) | 64.106 | 80.143 | 43.278 | 100.466 | 14.051 | 81.426 | 67.873 | 60.060 |
| Scope revert `eb00ac22e` (33 parents) | 52.171 | 82.775 | 40.931 | 92.117 | 15.804 | 70.953 | 56.785 | 56.917 |

**Open** — Two-lane local-release scheduling. The proposed default increased the slower lane from 237.181 to 243.178 seconds on the named selection. The dispatcher and history parser retain their merge-base behavior.

## Verification after restoring local-release scheduling

At `eb00ac22e3da7eb9a295ae632eb4a9d25605edf7`, every file under `scripts/` matches the pinned base. The source diff includes four Go packages, `internal/apextest`, `internal/sema`, `internal/soql` and `internal/vm`. Repository-wide `gofmt -l .` and `git diff --check` produced no findings. `go build -p 2 ./...` succeeded, and `go vet -p 2` passed on the four packages, `scripts` and `scripts/internal/cishard`.

| Verification | Package seconds | Passing parents | Passing subtests | Other outcomes |
|---|---:|---:|---:|---|
| `scripts`, pinned ordinary | 430.528 | 494 | 1,591 | 1 macOS-only skip |
| `scripts`, updated ordinary | 527.021 | 494 | 1,591 | Same skip |
| `scripts`, updated race | 439.510 | 494 | 1,591 | Same skip, zero race warnings |
| `scripts/internal/cishard`, updated ordinary | 1.283 | 20 | 41 | All passed |
| `scripts/internal/cishard`, updated race | 2.379 | 20 | 41 | All passed, zero race warnings |
| `internal/apextest`, `Shard` selection | 0.795 | 13 | 15 | All passed |
| `internal/repoguard`, updated ordinary | 48.295 | 113 | 3,530 | 1 pinned-base failure |

The three full `scripts` processes ran on the same three logical CPUs as an unprivileged Linux user with the documented linter, SQLite, Ruby/YAML, GNU time and ZIP installed. Each used Go 1.27.4, CGO, `-p 2 -count=1` and the default Go timeout. The updated ordinary process shared host capacity with build and vet. All three produced the same terminal name/action digest, `6388138cadb361a5e9706c25e8b23382ac1e6983731cda5b43577a3e0f4f500b`. The full repoguard run reproduced all 38 `TestPublicReleaseData` diagnostic lines byte for byte in their original order. Their SHA-256 was `d8c6c812cecfedaa091349b4f87b84a98083b8d238e30a7a5f45c3892f852d04` on both revisions.

For Apex, VM and SOQL, `go list -deps -test` gave the same 428 dependency entries from `799485a2383d273740884139095238631ae54833` through `eb00ac22e3da7eb9a295ae632eb4a9d25605edf7`. All 5,813 tracked build inputs across those dependencies had identical paths, modes and Git blobs. With that input set, full SOQL passed in 36.770 seconds and its race run passed in 145.701 seconds. Both recorded 500 passing parents, two existing skips and 2,006 passing subtests. The dedicated SOQL `NativeConformance` run passed six parents and 22 subtests in 13.604 seconds.

## December 4 focused verification

Both production set-assignment routes made zero duplicate scans for 32 and 96 plain strings. Restoring the linear scan produced 32 and 96 calls with the same survivors. Restoring full hydration in the SOSL projection produced writes in all five ancillary tables on cold and stale inputs. With the projection enabled, only EntityDefinition received rows.

The Cloud checkout resumed from `ce2c5a29e58014aa565cdda7e612910eebda724c`. Repository-wide `gofmt -l .` produced no paths, `go build -p 2 ./...` succeeded, and `go vet -p 2` passed for apextest, VM and SOQL with Go 1.27.4 and CGO enabled.

The ordinary named Apex selection passed in 336.684 seconds with one Go processor. All 33 parents and 1,634 subtests passed. After mapping each split parent back to its baseline family, the sorted test-name and terminal-action digest matched all 18 pinned-base digests. The shard checks passed all 13 parents and 15 subtests in 0.529 seconds.

The focused VM replay passed 19 parents and 310 subtests in 14.938 seconds. The full SOQL package completed in 21.728 seconds with 500 passing parents, two existing skips, and 2,006 passing subtests, including every NativeConformance and EntityDefinition equivalence case. The repository guard took 114.315 seconds. It passed 113 parents and 3,530 subtests. Its sole failure, `TestPublicReleaseData`, emitted the 38 pinned-base diagnostics. The SHA-256 over the sorted redacted output was `d8c6c812cecfedaa091349b4f87b84a98083b8d238e30a7a5f45c3892f852d04`.

Under the race detector, the same 19 VM parents and 310 subtests passed in 109.813 seconds. The full SOQL package took 98.241 seconds and reproduced its ordinary pass and skip set. Neither stream contained a race-detector warning.

The named Apex race run passed in 1,514.013 seconds. Every one of the 33 parents and 1,634 subtests passed with zero race warnings. The same per-family comparison matched all 18 pinned-base digests.

The VM NativeConformance selection passed all 97 parents in 359.925 seconds, with 4,091 passing subtests and the two existing skips. All 20 scheduler tests and their 41 subtests passed in 1.576 seconds. A fresh replay of `TestPublicReleaseData` in a detached checkout of the pinned base produced the same 38 redacted lines in the same order as the full candidate guard.

## OUT OF SCOPE

The pinned-base runs recorded below exercised the following failures.

P1 internal/repoguard/public_safety_test.go:109 — The public-data scan reports 38 findings in two files.

P1 internal/apextest/surf_native_conformance_test.go:45 — Queueable limits diverge from the captured async-options row at APIs 62 and 67.

P2 internal/vm/child_relationship_filter_test.go:257 — The child relationship feature inventory differs from its expected set.

P2 internal/vm/global_describe_walk_test.go:92 — The global-describe neighbor digest differs from its oracle.

P2 internal/vm/json_parser_disk_cache_test.go:16 — The parser cache payload differs from its byte oracle.

P2 internal/vm/value_cache_identity_test.go:17 — The persisted value cache differs from its parent oracle.

P2 internal/apextest/runner_test.go:4348 — The history phase counter can remain zero with one Go processor.

P2 internal/apextest/anonymous_declarations_test.go:133 — Declaration validation can exceed the two-second wall budget.

P2 internal/apextest/ipv4_split_suspension_test.go:23 — The IPv4 suspension subprocess timed out in the full pinned control.

P2 internal/apextest/regex_java_divergence_conformance_test.go:127 — Regex timeout rows vary with CPU contention and race instrumentation.

P2 internal/apextest/field_scan_perf_test.go:54 — Dotted-reference field scanning exceeds its allocation budget under race instrumentation.

P2 internal/apextest/field_scan_perf_test.go:67 — Lookup spelling and precedence scanning exceeds its allocation budget under race instrumentation.

P2 internal/apextest/file_digest_buffer_test.go:60 — File hashing can exceed its per-file allocation budget under race instrumentation.

P2 internal/apextest/request_source_read_test.go:518 — The disk-hit replay can reread inputs after its one-second proof expires.

P2 internal/vm/vm1_composite_list_key_review_test.go:171 — Composite alias removal can exceed the two-second wall budget.

P2 internal/vm/canvas_field_scaling_test.go:166 — Canvas paint scaling can exceed the growth bound in loaded runs.

P2 internal/vm/private_case_share_budget_test.go:12 — Private-case sharing can exceed the one-second wall budget.

## December 3 serial replay

The serial replay used Go 1.27.4, CGO, and two Go processors pinned to the same pair of logical CPUs for all tests. The control was `9326426a6066830ecba3253f7d311f67eb6f7d2b` and the candidate was `d6eb938469980c0760ec292233387748988ebe5a`. Repository-wide formatting, the build (`go build -p 2 ./...`), and vet on all three touched packages passed.

## Prepared-index verification on the integration host

The source under test was the prepared-index merge at `c8fa766867f1d66271edfb3aadd816f904e3baab`. Its Go files and shard data match `dca11110b217e7dd2a02bc3f2fb3b661802ddf6c`. The complete named replay produced 33 CPU and 33 heap profiles. All 1,634 original subtests passed. Normalized run and terminal events and per-case messages matched the 18 pinned parents. The comparison checked all 216 occurrences of an unchanged logging call whose Go source location moved from line 93 to 104. [Techniques by family](#named-profiles-with-the-prepared-child-relationship-index)

The first sweep reused the 18 pinned profiles on the same CPU pair. The 33 updated groups totaled 1,057.260 seconds while sharing that pair with a VM race process, against 1,453.082 seconds for the pinned controls. For the ten families below 2× in that comparison, both revisions ran again in adjacent processes while the VM still shared the CPUs. Three reached 2×. The remaining seven used the same CPU pair between VM race runs, when both CPUs were reserved for profiling. All seven exceeded 2×. The last column retains the fresh shared-CPU result for each rechecked family.

| Test | Base s | After, longest group s | After, all groups s | Longest-group speedup | Subtests before/after | Measurement | Adjacent shared-CPU speedup |
|---|---:|---:|---:|---:|---:|---|---:|
| `TestB5B9FeatureAccessMatrixStaticNativeRoutes` | 63.854 | 18.461 | 44.275 | 3.46× | 204/204 | Reserved pair | 1.78× |
| `TestRecordTypeVisibilityNativeConformance` | 83.425 | 39.512 | 39.512 | 2.11× | 16/16 | Fresh adjacent pair | 2.11× |
| `TestPermissionSetResidualsNativeConformance` | 53.308 | 18.445 | 67.536 | 2.89× | 78/78 | Reserved pair | 1.91× |
| `TestChangeDataCaptureCoalescingNativeProjectAndVMAPIRoutes` | 42.192 | 14.201 | 55.312 | 2.97× | 126/126 | Reserved pair | 1.56× |
| `TestChangeEventGridNativeConformance` | 49.792 | 22.440 | 36.254 | 2.22× | 57/57 | Reserved pair | 1.31× |
| `TestLazyStandardSpreadParityFeaturesDescribe2` | 86.313 | 41.309 | 41.309 | 2.09× | 0/0 | First sweep | — |
| `TestAssetAttributeSetupNativeRoutes` | 63.362 | 23.111 | 23.111 | 2.74× | 13/13 | First sweep | — |
| `TestInnerTypeReceiverNativeConformance` | 111.346 | 48.513 | 95.786 | 2.30× | 480/480 | Fresh adjacent pair | 2.30× |
| `TestDuplicateSaveBehaviorNativeRoutes` | 53.140 | 23.355 | 43.552 | 2.28× | 298/298 | Reserved pair | 1.79× |
| `TestB5B9FeatureTokenNativeRoutes` | 52.479 | 23.750 | 42.883 | 2.21× | 90/90 | Reserved pair | 1.55× |
| `TestDuplicateFuzzyPanelsNativeRoutes` | 52.909 | 25.309 | 40.163 | 2.09× | 102/102 | Reserved pair | 1.00× |
| `TestGridH3SavedPermissionInventoryNativeConformance` | 73.563 | 25.640 | 46.922 | 2.87× | 14/14 | Fresh adjacent pair | 2.87× |
| `TestDescribeMapWriteIsolationProjectRoutes` | 130.774 | 8.490 | 8.490 | 15.40× | 1/1 | First sweep | — |
| `TestChildSemiJoinMatrixNativeConformance` | 50.659 | 17.418 | 30.716 | 2.91× | 148/148 | First sweep | — |
| `TestEntityDefinitionSoslNativeConformance` | 171.076 | 45.082 | 45.082 | 3.79× | 4/4 | First sweep | — |
| `TestDescribeMapWriteIsolationProjectRoutes67` | 126.090 | 8.574 | 8.574 | 14.71× | 1/1 | First sweep | — |
| `TestDescribeMapWriteIsolationProjectRoutesNamespaced62` | 136.315 | 9.042 | 9.042 | 15.08× | 1/1 | First sweep | — |
| `TestDescribeMapWriteIsolationProjectRoutesNamespaced67` | 154.006 | 10.561 | 10.561 | 14.58× | 1/1 | First sweep | — |

### Completed package results on the integration host

| Completed run | Command wall s | Go package s | Parent pass/fail/skip | Subtest pass/fail/skip |
|---|---:|---:|---:|---:|
| Pinned VM, ordinary | 18,098 | 17,058.848 | 5,155/6/8 | 39,159/1/2 |
| Prepared-index VM, ordinary | 8,165 | 7,743.131 | 5,159/5/8 | 39,179/1/2 |
| Pinned SOQL, ordinary | 68 | 57.595 | 499/0/2 | 2,002/0/0 |
| Prepared-index SOQL, ordinary | 109 | 90.009 | 500/0/2 | 2,006/0/0 |
| Prepared-index SOQL, race | 527 | 342.614 | 500/0/2 | 2,006/0/0 |
| Prepared-index SOQL, NativeConformance | 34 | 25.374 | 6/0/0 | 22/0/0 |
| Pre-index VM, race | 24,174 | 24,160.353 | 5,154/6/8 | 39,176/2/2 |

The full updated VM package ran 2.20× faster. It preserved every original parent and subtest and added three passing equivalence parents with 20 subtests. All 97 VM NativeConformance parents passed in the ordinary selection. Three inherited failures emitted identical diagnostics. The disk payload oracle reported the same SHA-256 values at the same assertion, with only elapsed time in a nested Go test banner changing. The original composite alias timing failure passed on the updated source.

The fifth failing VM parent was the canvas growth guard. At the first size increase, pinned StaticDecimal paint grew 33.33× and updated InstanceObject paint grew 28.75×, both against the unchanged 25× limit. Both shapes then ran on one reserved CPU in pinned, updated, updated, pinned order. They passed all three sizes (10,000, 100,000 and 400,000 pixels) on every run. The parent took 1,349.64 seconds in the full pinned suite and 582.56 seconds in the full updated suite.

SOQL's ordinary and race inventories and terminal outcomes matched. Whole-package jobs overlapped on the integration host. A separate two-CPU comparison took 29.005 seconds on the base and 29.096 seconds on the prepared source. It kept every pinned outcome and added the full-view differential parent with four subtests. No Go data-race warning appeared in its full race stream. On the prepared-index source, repository-wide formatting, build, vet, both shard partition guards and all 20 scheduler tests passed. The full repository guard executed 114 parents and 3,530 subtests. Its one failing parent emitted the same 38 diagnostics in the same order as the pinned base.

Eight focused race replays of the tooling declaration budget used two Go processors and the same pair of CPUs in alternating order. Both revisions passed three times and exceeded the two-second limit once. All eight passed the declaration-order assertion. The validation implementation and its budget test are byte-identical to the pinned base.

## Named race verification

The 33 Apex scheduling groups ran together under the race detector with an anchored list of their exact names, Go 1.27.4, CGO enabled and `GOMAXPROCS=1`. The normalized names and terminal actions matched the 18 pinned families, including all 1,634 original subtests. SHA-256 over those records was `f810cc1fac43e98d129d88707820b801d4e4d7e4848b05bfa0c66151e0ab7452`. The runtime, tests and shard inventory were identical to the profiled revision at `dca11110b217e7dd2a02bc3f2fb3b661802ddf6c`.

| Named race selection | Package s | Passing parents | Passing subtests | Race warnings |
|---|---:|---:|---:|---:|
| Apex, all 18 measured families | 1397.133 | 33 | 1634 | 0 |
| VM, prepared child targets, describe-map heap pricing and string-set transport against their original walks | 24.316 | 3 | 20 | 0 |
| SOQL, EntityDefinition against the full virtual schema view | 1.934 | 1 | 4 | 0 |

Repository-wide Go formatting and `go build -p 2 ./...` passed. Vet passed for all three touched packages. A named replay of `TestPublicReleaseData` failed in 89.513 seconds. Its 38 diagnostics matched the pinned digest, and none referred to this report.

## Integration host measurements before the prepared child relationship index

The integration commit is `1b88002ed6bc6fb42d8f0022201000a29c4f5458`. Its source and scheduling data match the first-parent implementation at `017b6f523aa167f15ee99f3ee98aa452ec94917c`. The control uses the pinned base `9326426a6066830ecba3253f7d311f67eb6f7d2b`. Both ran with Go 1.27.4 and CGO on the same host.

### Matched family profiles on the integration host

| Test | Before s | After, longest group s | After, all groups s | Longest-group speedup | Subtests before/after | Parents before/after | Technique |
|---|---:|---:|---:|---:|---:|---:|---|
| `TestB5B9FeatureAccessMatrixStaticNativeRoutes` | 60.826 | 18.665 | 52.437 | 3.26× | 204/204 | 1/3 | Independent projects run two at a time, grouped by profile and document-generation API range. |
| `TestRecordTypeVisibilityNativeConformance` | 66.980 | 28.593 | 28.593 | 2.34× | 16/16 | 1/1 | Immutable describe-map heap pricing and independent route workers. |
| `TestPermissionSetResidualsNativeConformance` | 58.246 | 25.264 | 82.920 | 2.31× | 78/78 | 1/4 | Group by API and captured class, balancing flow and access probes with async and finish cases. Each group owns its project. |
| `TestChangeDataCaptureCoalescingNativeProjectAndVMAPIRoutes` | 42.880 | 19.642 | 58.935 | 2.18× | 126/126 | 1/4 | Independent API and method groups. Each disk replay keeps its original cold and warm sequence. |
| `TestChangeEventGridNativeConformance` | 49.419 | 27.486 | 43.672 | 1.80× | 57/57 | 1/2 | Separate captured API ranges at API 60, with shared VM heap pricing. The parallel test experiment was dropped. |
| `TestLazyStandardSpreadParityFeaturesDescribe2` | 86.313 | 38.772 | 38.772 | 2.23× | 0/0 | 1/1 | Skip copying and sorting child relationship edges with no matching parent. |
| `TestAssetAttributeSetupNativeRoutes` | 63.362 | 14.753 | 14.753 | 4.29× | 13/13 | 1/1 | Independent saved-test projects run two at a time. |
| `TestInnerTypeReceiverNativeConformance` | 60.973 | 20.634 | 40.561 | 2.95× | 480/480 | 1/2 | Independent API tests run two capture rows at a time. Each cold run precedes its warm run. |
| `TestDuplicateSaveBehaviorNativeRoutes` | 41.653 | 35.506 | 56.304 | 1.17× | 298/298 | 1/2 | Independent API tests run two group projects at a time. |
| `TestB5B9FeatureTokenNativeRoutes` | 66.105 | 24.576 | 45.182 | 2.69× | 90/90 | 1/2 | Independent captured profiles run two project routes at a time. |
| `TestDuplicateFuzzyPanelsNativeRoutes` | 40.436 | 24.088 | 43.767 | 1.68× | 102/102 | 1/2 | Group by presence of pinned methods. Two independent projects run at a time. All pin consumers share one final inventory check. |
| `TestGridH3SavedPermissionInventoryNativeConformance` | 46.969 | 18.969 | 34.822 | 2.48× | 14/14 | 1/2 | Group the captured saved-test APIs at version 60. Each test runs two private projects at a time. |
| `TestDescribeMapWriteIsolationProjectRoutes` | 130.774 | 8.751 | 8.751 | 14.94× | 1/1 | 1/1 | Index plain strings during set coercion and reuse immutable heap prices. |
| `TestChildSemiJoinMatrixNativeConformance` | 50.659 | 12.004 | 23.534 | 4.22× | 148/148 | 1/2 | Independent API tests reuse their frozen config-only project. Each anonymous row gets a private VM and org. |
| `TestEntityDefinitionSoslNativeConformance` | 171.076 | 35.867 | 35.867 | 4.77× | 4/4 | 1/1 | Build only the private EntityDefinition table used by SOSL. The original four-route test runs in one process. |
| `TestDescribeMapWriteIsolationProjectRoutes67` | 126.090 | 6.454 | 6.454 | 19.54× | 1/1 | 1/1 | Index plain strings during set coercion and reuse immutable heap prices. |
| `TestDescribeMapWriteIsolationProjectRoutesNamespaced62` | 136.315 | 8.870 | 8.870 | 15.37× | 1/1 | 1/1 | Index plain strings during set coercion and reuse immutable heap prices. |
| `TestDescribeMapWriteIsolationProjectRoutesNamespaced67` | 154.006 | 8.596 | 8.596 | 17.92× | 1/1 | 1/1 | Index plain strings during set coercion and reuse immutable heap prices. |

Across all groups, the isolated package times summed to 1,453.082 seconds before and 632.790 after (2.30×). The longest-group comparison reached 2× in 15 of 18 families. Comparing each base process to the sum of all its groups reached 2× in 9 of 18.

All 18 original parents and all 33 shipping groups passed. Both revisions ran and passed the same 1,634 subtests. That gives 1,652 tests before and 1,667 after, counting parents. Each group ran in a fresh process with matching CPU and allocation profiles on the same two CPUs. The base ran first for alternating families. Package elapsed seconds include all child work. The longest group measures a contribution to one shard. The all-groups column counts the time of every process.

The case comparison checked every original child path, run and terminal action, and compared the ordered text emitted within each case. In the inner-type receiver test, Go moved its generated log-source prefix from line 93 to 104 at the same unchanged logging statement. All 216 native messages, including captured row locations and outcomes, matched byte for byte. The only test-harness metadata removed from message comparison were the scheduling banners and their durations. The native fixtures and expected output files were byte-identical at both revisions.

#### Reverse-order checks

Every family below 2× in the first sweep was measured again in reverse order, including all its groups and the exact subtest and message comparison. Both measurements are retained.

| Family | Base s | Longest s | All groups s | Subtests |
|---|---:|---:|---:|---:|
| TestChangeEventGridNativeConformance | 53.825 | 25.352 | 41.998 | 57 |
| TestDuplicateSaveBehaviorNativeRoutes | 52.776 | 22.613 | 43.375 | 298 |
| TestDuplicateFuzzyPanelsNativeRoutes | 51.845 | 16.591 | 31.901 | 102 |

### Unsharded integration-host results

| Completed process | Command s | Go package s | Parent pass/fail/skip | Subtest pass/fail/skip |
|---|---:|---:|---:|---:|
| Base Apex | 90,319 | 89,000.525 | 4,096/4/15 | 227,558/5/0 |
| Integrated Apex NativeConformance | 13,629 | 13,619.559 | 1,514/1/0 | 56,426/5/0 |
| Base VM | 18,098 | 17,058.848 | 5,155/6/8 | 39,159/1/2 |
| Integrated VM | 4,612 | 4,604.170 | 5,159/4/8 | 39,180/0/2 |
| Integrated VM NativeConformance | 632 | 620.489 | 97/0/0 | 4,091/0/2 |
| Base SOQL | 68 | 57.595 | 499/0/2 | 2,002/0/0 |
| Integrated SOQL | 152 | 47.093 | 500/0/2 | 2,006/0/0 |
| Integrated SOQL NativeConformance | 18 | 12.459 | 6/0/0 | 22/0/0 |
| Integrated SOQL race | 597 | 416.972 | 500/0/2 | 2,006/0/0 |

The complete ordinary VM package ran 3.71× faster. Every original parent and subtest ran. The two new equivalence tests and their 20 subtests passed. The four remaining failures also occurred at the base. Three emitted identical diagnostics. The disk-payload oracle reported the same digest at the same assertion. Its nested Go failure banner changed from 0.01 to 0.00 seconds. Two previous timing failures passed. The composite alias budget test fell from 2.03 to 1.11 seconds, and canvas field scaling fell from 1,349.64 to 385.50. A separate shared-describe consumer, `TestNamesOnlyGlobalDescribeMatchesCompletedSpread`, fell from 4,641.75 to 1,082.42 seconds with the same 42 passing subtests.

SOQL retained every original outcome and added a passing full-view equivalence test with four subtests. Its ordinary and race runs had identical inventories and outcomes. The explicit SOQL and VM native selectors also matched every corresponding full-package case. Command wall includes startup and linking. Go package time comes from the terminal JSON event.

The base Apex package finished with failures in the tooling declaration validation time budget, the IPv4 suspension child-process timeout, the single-processor history-phase counter and the Surf queueable limit comparison. It passed 1,507 of 1,508 native parents. The integrated ordinary Apex invocation began on the same CPU when this control finished. The separate integrated Apex native invocation passed 1,514 of 1,515 parents. Its seven new scheduling parents preserved all 56,431 original subtest outcomes. The Surf family reproduced all 1,134 ordered run and terminal events for 567 tests. Both failing API leaves emitted the same eight diagnostic lines. SHA-256 over their concatenated text is `403085731e6878b55f59c0bf8a043253e02d32dd60a2a2dbc7ebaffda6815385` on both revisions.

The compiled VM race registries contained 5,166 base parents and 5,168 integrated parents. Every base test was present. The two added parents compare immutable describe-map heap pricing and string-set transport with the original walks. Both passed under the race detector in a focused run alongside the four child-describe baseline checks, with six parents and 26 subtests passing in 154.577 seconds.

### Shared runtime costs

On the API 62 describe-map replay, the old set duplicate scan accounted for 119.16 of 129.75 sampled CPU seconds. The shipping replay sampled 9.81 CPU seconds in total and none in that scan. In record-type visibility, the strict heap walk fell from 35.07 to 3.53 sampled CPU seconds. Lazy describe child-relationship enumeration fell from 58.63 to 19.32 sampled CPU seconds. Across the full lazy test, sampled allocations fell from 16.27 GiB to 2.92 GiB.

For EntityDefinition SOSL, record discovery fell from 137.43 to 22.26 sampled CPU seconds. Allocations across its four routes fell from 54.08 GiB to 7.99 GiB. Each profile was taken in the process used for the corresponding timing above.

### Additional child-describe trials

A separately profiled implementation at `09b7e58c277ce0f7ee55c3da35fcd61f7ee48746` kept the original 18 parent tests. Its summed isolated wall fell from 5,482.60 to 2,693.19 seconds on one CPU. Both revisions passed the same 1,634 subtests with identical per-case output. The integrated tree retains the existing branch implementation and its 33 scheduling groups. The prototype is the second parent of `1b88002ed6bc6fb42d8f0022201000a29c4f5458`.

Two additional experiments on that branch tried to reduce the remaining cost of finding child relationships for lazy describe. The first skipped the sort for a single matching relationship. The second also read the API version once per traversal. The original full-sort comparison passed. Each timing below is a separate `TestLazyStandardSpreadParityFeaturesDescribe2` package process with CPU and allocation profiling on one CPU.

| Variant | Order | Existing code s | Trial s |
|---|---|---:|---:|
| One matching relationship | Existing first, initial pair | 173.524 | 42.997 |
| One matching relationship | Trial first | 43.423 | 55.473 |
| One matching relationship | Existing first | 47.211 | 44.410 |
| One matching relationship | Trial first | 52.170 | 44.830 |
| Single match and API version | Trial first | 51.479 | 46.232 |
| Single match and API version | Existing first | 44.544 | 49.745 |

The first control sampled 108.72 CPU seconds. The reversed control sampled 41.28. Across the three warmed single-match pairs, the medians were 47.211 and 44.830 seconds, a 5.0% gain. Across the two combined pairs they were 48.012 and 47.989 seconds, a 0.05% gain. Both fell below the 10% threshold and were dropped.

## Initial optimization pass

Base `9326426a6066830ecba3253f7d311f67eb6f7d2b`. The first matched sweep used candidate runtime and test sources at `eaf5ff0c0a215cf62393b33bd5061dec0e29622b`, with the final ChangeEventGrid scheduling weights at `518bca5ca3a23ae718fda4d58728702226f14ab4`. Go 1.27.4 on linux/amd64, CGO enabled, GOMAXPROCS=2. Each matched process ran with affinity to the same two CPUs. The baseline profiles and the final-source candidate sweep used the same CPU affinity and Go configuration. Other verification processes used separate CPUs and shared memory bandwidth.

The prepared child relationship index at `dca11110b217e7dd2a02bc3f2fb3b661802ddf6c` added a later optimization for `TestLazyStandardSpreadParityFeaturesDescribe2`. An adjacent pinned-base and updated-source pair took 68.211 and 14.124 seconds (4.83×) and passed the same single parent. The first sweep below measured the earlier source. Updated-source verification is recorded at the end.

Each named test ran through `go test -p 2 -json -count=1 -timeout=0` with an anchored name and a separate CPU and allocation profile. Elapsed seconds come from the terminal package event, which includes paused parallel children. The candidate column shows the longest independently schedulable test in a family. The sum column includes every process in that family.

| Test | Base s | Candidate s | Candidate sum s | Speedup | Subtests before/after | Technique |
|---|---:|---:|---:|---:|---:|---|
| `TestB5B9FeatureAccessMatrixStaticNativeRoutes` | 48.314 | 20.656 | 49.432 | 2.34× | 204/204 | Independent projects run two at a time, grouped by profile and document-generation API range. |
| `TestRecordTypeVisibilityNativeConformance` | 88.242 | 29.348 | 29.348 | 3.01× | 16/16 | Immutable describe-map heap pricing and independent route workers. |
| `TestPermissionSetResidualsNativeConformance` | 63.519 | 18.577 | 69.781 | 3.42× | 78/78 | Group by API and captured class, balancing flow and access probes with async and finish cases. Each group owns its project. |
| `TestChangeDataCaptureCoalescingNativeProjectAndVMAPIRoutes` | 38.734 | 17.850 | 67.752 | 2.17× | 126/126 | Independent API and method groups. Each disk replay keeps its original cold and warm sequence. |
| `TestChangeEventGridNativeConformance` | 49.948 | 22.858 | 36.642 | 2.19× | 57/57 | Separate captured API ranges at API 60, with shared VM heap pricing. The parallel test experiment was dropped. |
| `TestLazyStandardSpreadParityFeaturesDescribe2` | 89.454 | 52.313 | 52.313 | 1.71× | 0/0 | Skip copying and sorting child relationship edges with no matching parent. |
| `TestAssetAttributeSetupNativeRoutes` | 83.627 | 14.867 | 14.867 | 5.63× | 13/13 | Independent saved-test projects run two at a time. |
| `TestInnerTypeReceiverNativeConformance` | 83.146 | 29.012 | 52.076 | 2.87× | 480/480 | Independent API tests run two capture rows at a time. Each cold run precedes its warm run. |
| `TestDuplicateSaveBehaviorNativeRoutes` | 58.947 | 23.140 | 44.979 | 2.55× | 298/298 | Independent API tests run two group projects at a time. |
| `TestB5B9FeatureTokenNativeRoutes` | 52.957 | 24.414 | 46.598 | 2.17× | 90/90 | Independent captured profiles run two project routes at a time. |
| `TestDuplicateFuzzyPanelsNativeRoutes` | 63.105 | 31.540 | 58.228 | 2.00× | 102/102 | Group by presence of pinned methods. Two independent projects run at a time. All pin consumers share one final inventory check. |
| `TestGridH3SavedPermissionInventoryNativeConformance` | 50.751 | 23.536 | 42.151 | 2.16× | 14/14 | Group the captured saved-test APIs at version 60. Each test runs two private projects at a time. |
| `TestDescribeMapWriteIsolationProjectRoutes` | 141.060 | 11.672 | 11.672 | 12.09× | 1/1 | Index plain strings during set coercion and reuse immutable heap prices. |
| `TestDescribeMapWriteIsolationProjectRoutes67` | 154.522 | 16.100 | 16.100 | 9.60× | 1/1 | Index plain strings during set coercion and reuse immutable heap prices. |
| `TestDescribeMapWriteIsolationProjectRoutesNamespaced62` | 178.045 | 18.245 | 18.245 | 9.76× | 1/1 | Index plain strings during set coercion and reuse immutable heap prices. |
| `TestDescribeMapWriteIsolationProjectRoutesNamespaced67` | 177.691 | 11.865 | 11.865 | 14.98× | 1/1 | Index plain strings during set coercion and reuse immutable heap prices. |
| `TestChildSemiJoinMatrixNativeConformance` | 68.263 | 14.486 | 28.352 | 4.71× | 148/148 | Independent API tests reuse their frozen config-only project. Each anonymous row gets a private VM and org. |
| `TestEntityDefinitionSoslNativeConformance` | 184.327 | 31.611 | 31.611 | 5.83× | 4/4 | Build only the private EntityDefinition table used by SOSL. The original four-route test runs in one process. |

Completed families cover 18 baseline and 33 candidate top-level tests, plus 1634 and 1634 subtests, respectively. Comparisons use the full subtest path and terminal action after mapping each new top-level name to its original family. The digest of the completed baseline records is `35adb3946c25867dff4dd46dc7fd7bafde5816b7a554ad2396362c253f566cbd`.

Across all selected groups, total process time fell from 1,674.652 to 682.012 seconds (2.46×). The longest isolated process fell from 184.327 to 52.313 seconds. Comparing each base test to its longest candidate group, 17 of 18 families reached 2×. Comparing it to the sum of its candidate groups, 8 of 18 reached 2×. Splitting increased total process time by 1.118 seconds for static feature access, 6.262 seconds for permission residuals and 29.018 seconds for CDC coalescing. Their longest groups fell to 20.656, 18.577 and 17.850 seconds, respectively. The release host's eight-shard wall time depends on the placement of these groups alongside the other tests.

Every family below 2× in the initial final-source sweep was remeasured with the base immediately before all of its candidate groups. The table uses that full repeat for each selected family. The comparison includes the API 67 namespaced describe-map test in addition to the three variants named explicitly in the request. The extra top-level tests let the eight-shard allocator place independent route or API groups. All original leaf tests retain their names after mapping each new parent to its original family.

`TestLazyStandardSpreadParityFeaturesDescribe2` reached 1.71× in the isolated comparison. It also passed in both unsharded package runs, taking 73.331 seconds on the base and 43.927 seconds on the candidate (1.67×). Both measurements fell below the 2× target.

The complete named selection also passed inside both unsharded Apex processes on the resumed host. All 18 base parents, all 33 candidate parents and all 1,634 subtests on each revision passed. After mapping the additional parents to their original families, the SHA-256 of the sorted full paths and terminal actions was `f810cc1fac43e98d129d88707820b801d4e4d7e4848b05bfa0c66151e0ab7452` on each revision (one UTF-8 line per distinct path, with a tab before the action). Summed parent run-to-pass times were 2,477.732 seconds on the base and 745.314 seconds on the candidate. These intervals include contention with the other verification processes.

The permission groups were then rebalanced without adding parents. In alternating candidate trials, the longest group fell from 25.038 to 20.778 seconds (17.0%) and all-group time fell from 78.578 to 74.651 seconds. Both layouts passed all 78 subtests. The main table uses a fresh pinned-base and final-source replay for these four groups.

## Matched profiles on the final runtime

These anchored runs used Go 1.27.4, CGO, two Go processors on the same pair of logical CPUs, and individual CPU and heap profiles. Each reported family passed on both revisions. The full multiset of subtest paths and terminal actions matched after mapping each new parent to its original family. Seconds come from the terminal package events. Other checks used separate logical CPUs on the same host.

| Test | Before s | After, longest group s | After, all groups s | Subtests before / after |
|---|---:|---:|---:|---:|
| `TestB5B9FeatureAccessMatrixStaticNativeRoutes` | 165.737 | 49.176 | 127.925 | 204 / 204 |
| `TestRecordTypeVisibilityNativeConformance` | 161.072 | 64.564 | 64.564 | 16 / 16 |
| `TestPermissionSetResidualsNativeConformance` | 144.287 | 94.637 | 225.473 | 78 / 78 |
| `TestChangeDataCaptureCoalescingNativeProjectAndVMAPIRoutes` | 198.709 | 64.234 | 155.743 | 126 / 126 |
| `TestChangeEventGridNativeConformance` | 107.892 | 101.857 | 175.090 | 57 / 57 |
| `TestLazyStandardSpreadParityFeaturesDescribe2` | 658.219 | 212.705 | 212.705 | 0 / 0 |
| `TestAssetAttributeSetupNativeRoutes` | 162.712 | 97.811 | 97.811 | 13 / 13 |
| `TestInnerTypeReceiverNativeConformance` | 171.702 | 83.674 | 139.151 | 480 / 480 |
| `TestDuplicateSaveBehaviorNativeRoutes` | 137.690 | 107.641 | 196.657 | 298 / 298 |
| `TestB5B9FeatureTokenNativeRoutes` | 246.476 | 97.074 | 170.044 | 90 / 90 |
| `TestDuplicateFuzzyPanelsNativeRoutes` | 138.459 | 85.959 | 119.264 | 102 / 102 |
| `TestGridH3SavedPermissionInventoryNativeConformance` | 68.866 | 105.885 | 155.068 | 14 / 14 |
| `TestDescribeMapWriteIsolationProjectRoutes` | 361.725 | 10.504 | 10.504 | 1 / 1 |
| `TestDescribeMapWriteIsolationProjectRoutes67` | 320.376 | 62.167 | 62.167 | 1 / 1 |
| `TestDescribeMapWriteIsolationProjectRoutesNamespaced62` | 524.468 | 28.450 | 28.450 | 1 / 1 |
| `TestDescribeMapWriteIsolationProjectRoutesNamespaced67` | 379.191 | 8.066 | 8.066 | 1 / 1 |
| `TestChildSemiJoinMatrixNativeConformance` | 127.345 | 45.808 | 87.957 | 148 / 148 |
| `TestEntityDefinitionSoslNativeConformance` | 351.602 | 60.699 | 60.699 | 4 / 4 |

The full selection passed 18 baseline and 33 candidate parents and 1,634 subtests on each revision. The sorted normalized paths and outcomes had SHA-256 `f810cc1fac43e98d129d88707820b801d4e4d7e4848b05bfa0c66151e0ab7452`. Techniques appear in the family table above.

<!-- matched profile table ends -->

## Profile evidence

- The API 62 describe-map isolation replay sampled 130.71 of 146.08 CPU seconds in the set duplicate scan. Large sets of plain strings now use an exact-text index scoped to one coercion. Each unsupported value resumes the original scan over the full surviving prefix. The scan comparison passed all 20 cases covering the size threshold, case sensitivity, insertion history, mixed values and coercion errors.
- Record-type replay sampled 47.92 CPU seconds under the strict heap walk. Pricing the frozen describe-map entries and replaying each token identity reduced this to 2.49 seconds. Explicit heap samples still perform the complete walk. The comparison covers prior aliases, detached maps and unsupported token shapes.
- In the feature describe replay, early rejection of children whose prepared relationships cannot reach the requested parent reduced sampled relationship enumeration from 55.98 to 28.56 CPU seconds. The existing ordered, byte-for-byte full-walk goldens passed. A second experiment filtered cached definitions before candidate selection. Sampled CPU rose from 49.98 to 73.38 seconds, so this change was dropped. A third trial reduced the prepared target lookup to one map read for simple parent names. Wall time rose from 50.656 to 54.350 seconds, so that change was also dropped. Eager and lazy runs stay sequential because they set the same process-wide spread mode.
- In the reserved-CPU ChangeEventGrid profiles, the strict heap check sampled 23.05 CPU seconds across all 19 base APIs. The two candidate groups sampled 8.93 and 2.52 seconds in the same check. The base profile sampled 0.02 seconds in project copying and 0.05 seconds in index loading.
- The SOSL replay sampled 119.09 CPU seconds building and searching EntityDefinition. The original four native cells sampled 192.72 CPU seconds in total. Building only the private EntityDefinition table reduced this to 52.47 seconds. The full-view comparison covers empty, explicit, hydrated and changed orgs, record contents, sharing metadata and isolation of returned rows.
- The child semi-join baseline spent 44.32 seconds in 74 anonymous rows and 10.15 seconds in 74 saved-test rows. Each anonymous source still compiles at its captured API. Its config-only project and frozen org template are reused within that API, and each execution receives a private VM and org.

## Test experiments

The parallel ChangeEventGrid experiment took 36.209 seconds against 39.857 seconds (9.2% improvement) and was dropped. The final suite partitions this fixture by captured API. Running both permission APIs concurrently also regressed and was dropped. The final permission and CDC tests preserve the native row inventories and the original strict, cold and warm routes.

Running static feature-access projects two at a time took 28.953 seconds against 48.314 seconds before the profile split. Before further partitioning, the duplicate-save and fuzzy families took 30.524 and 47.377 seconds against baselines of 49.177 and 63.105 seconds. All fuzzy groups that can consume a residual pin run under one parent, which checks the entire residual inventory after its workers join. The saved permission inventory took 31.085 seconds against 50.751 seconds before its API split.

## ChangeEventGrid scheduling weights

Three single-CPU replays per group measured median wall times of 20.608 seconds for APIs 50–59 and 12.520 seconds for APIs 60–68. The two bracketing pinned-base runs took 47.703 and 44.635 seconds. All three candidate pairs matched all 57 base subtest names and outcomes.

With the updated weights, formatting, the full build and vet on all three touched packages passed. All 13 Apex shard tests and their 15 subtests passed, as did the 20 cishard tests and their 41 subtests. The repository guard finished in 280.805 seconds with one failing parent, `TestPublicReleaseData`. Its 38 redacted diagnostic lines matched a fresh pinned-base replay byte for byte. SHA-256 over their sorted JSON output strings, retaining indentation and newlines, was `d8c6c812cecfedaa091349b4f87b84a98083b8d238e30a7a5f45c3892f852d04` on both revisions.

## Whole-package wall time

| Package | Base s | Candidate s | Base outcome | Candidate outcome |
|---|---:|---:|---|---|
| apextest (prepared-index revision, different hosts) | 89000.525 | 34575.989 | fail | fail |
| vm (prepared-index revision, integration host) | 17058.848 | 7743.131 | fail | fail |
| soql (prepared-index revision, matched host) | 29.005 | 29.096 | pass | pass |
| apextest (earlier revision, resumed host) | — | 38646.455 | interrupted | fail |
| vm | 17033.837 | 15311.120 | fail | fail |
| vm (resumed host, complete registry) | 4924.005 | 4534.130 | fail | fail |
| soql | 313.721 | 292.068 | pass | pass |

The first Apex row gives complete package times from two hosts. Both ran 227,563 subtests and recorded the same five failing subtests under Surf. The extra 15 candidate parents are the new scheduling groups. Through `TestSecurityAccessOrgConformance`, the pinned and prepared-index processes took 30,822.783 and 26,675.442 seconds to complete 167,803 subtests.

Package processes overlapped other verification work. Their wall times include contention. The matched per-test runs used a fixed pair of reserved CPUs. During overlapping Apex runs, the local ordinary candidate had one dedicated logical CPU and its race repeat had two. The host had a four-CPU quota and 16 GiB of memory. After the resumed race process overtook the local copy, those CPUs became available to the remaining local checks.

In the original paired unsharded Apex runs, both revisions completed 167,803 subtests through `TestSecurityAccessOrgConformance`. The base reached that parent in 30,822.783 seconds (3,299 top-level tests) and the candidate in 28,532.591 seconds (3,314 top-level tests), 2,290.192 seconds earlier (7.43%). The additional 15 parents are the split scheduling groups. This comparison covers the shared prefix measured before the reconnect.

## Verification

| Run | Status | Elapsed s | Top-level pass/fail/skip | Subtest pass/fail/skip |
|---|---|---:|---:|---:|
| Candidate apextest (resumed host) | apextest fail | 38646.455 | 4113/2/15 | 227557/6/0 |
| Candidate apextest (second host) | apextest fail | apextest 44946.215 | 4114/1/15 | 227558/5/0 |
| Base vm | vm fail | vm 17033.837 | 5156/5/8 | 39160/0/2 |
| Base vm (resumed host, complete registry) | vm fail | 4924.005 | 5157/4/8 | 39160/0/2 |
| Candidate vm | vm fail | vm 15311.120 | 5159/4/8 | 39180/0/2 |
| Candidate vm (resumed host) | vm fail | 4534.130 | 5158/5/8 | 39178/2/2 |
| Race apextest (resumed host) | pre-index fail | 119864.198 | 4109/6/15 | 227552/11/0 |
| Race apextest (interrupted tool session) | interrupted before package result | — | 958/0/14 | 53338/0/0 |
| Race vm (resumed host) | vm fail | 28819.092 | 5153/7/8 | 39175/2/2 |
| Race vm (second host) | vm fail | vm 44294.432 | 5152/8/8 | 39170/7/2 |
| NativeConformance in vm | vm pass | vm 2157.072 | 97/0/0 | 4091/0/2 |
| NativeConformance in apextest (resumed host) | fail, matched pinned base | 13831.726 | 1514/1/0 | 56426/5/0 |
| Repository guard before the final ChangeEventGrid weights | repoguard fail | repoguard 188.963 | 113/1/0 | 3530/0/0 |
| Shard inventory | apextest pass | apextest 0.401 | 1/0/0 | 0/0/0 |
| Shard tooling | cishard pass | cishard 13.903 | 20/0/0 | 41/0/0 |
| Base soql | soql pass | soql 313.721 | 499/0/2 | 2002/0/0 |
| Candidate soql | soql pass | soql 292.068 | 500/0/2 | 2006/0/0 |
| Race soql | soql pass | soql 194.078 | 500/0/2 | 2006/0/0 |
| NativeConformance in soql | soql pass | soql 107.553 | 6/0/0 | 22/0/0 |
| Apex shard selection, final weights | apextest pass | apextest 2.078 | 13/0/0 | 15/0/0 |
| Repository guard, final layout | repoguard fail, 38 matched base diagnostics | repoguard 280.805 | 113/1/0 | 3530/0/0 |
| Repository guard (resumed host) | fail, same 38 diagnostics on base | 193.153 | 113/1/— | unreported |

The pinned-base and candidate race binaries replayed both families that failed in the ordinary candidate package. On the same logical CPU, the complete Surf family took 125.057 and 119.115 seconds. All 567 terminal actions and both native diagnostic blocks matched across the two race replays and the ordinary replays. The complete regex family took 75.916 and 71.991 seconds. Both race binaries passed 2,170 subtests and hit the original two-second regex timeout on the same six rows. All 2,177 names and actions matched (SHA-256 `a94fc638c04e1284ef2721238a84f175b4c8dcabfdbf81151a2eb019512b65e2`). The six assertion diagnostics also matched byte for byte across all 30 output lines (SHA-256 `64425227b908b350565823bdc81f5db40ba007e82638561a0dbcdd9f72857dfb`, including the row names and excluding Go test banners). None of these four race replays emitted a Go race warning.

The unsharded Apex race run exceeded the field-scan allocation budgets in `TestFieldScanDottedReferenceAllocationBudget` (700 allocations against 450) and `TestFieldScanPreservesLookupSpellingAndPrecedence` (811 against 500). The exact race binaries replayed all four field-scan parents and both subtests on one CPU in base, candidate, candidate, base order. The same two parents failed in all four runs. Dotted-reference allocations ranged from 688 to 702 on the base and 698 to 731 on the candidate. Lookup allocations ranged from 786 to 790 on the base and 800 to 803 on the candidate. The other two parents and both subtests passed each time. The scanner sources and assertions match the pinned revision, and none of these diagnostics was a Go race warning.

The full Apex race run measured 9,694 bytes per file in `TestCurrentFileDigestAllocationBudget` against its 8,192-byte limit. Four one-CPU replays of the complete `TestCurrentFileDigest` family on the exact race binaries measured 8,695 and 9,856 on the base and 10,348 and 8,545 on the candidate. All four runs failed the same assertion. The other six parents and all six subtests passed in each run. The file-digest implementation and allocation assertion are unchanged, and the race detector emitted no warning in the replays.

The VM base and candidate both failed `TestChildRelationshipFilterFeatureListIsComplete` with the same diagnostic (SHA-256 prefix `be1876d3510dbc3a`). The repository guard also failed on both revisions. The complete candidate guard and matching base diagnostic digest are recorded in the resumed-host appendix.

The focused race verification for the VM and SOQL equivalence paths passed eight top-level tests and 31 subtests. The SOQL package preserved its two base skips and added the four-case projection differential. All captured conformance and VM/SOQL testdata files match the pinned revision byte for byte.

The first SOQL race process reached the ordinary ten-minute timeout under shared CPU. With two dedicated CPUs, the same command passed in 194.078 seconds with 500 top-level passes, two existing skips, 2,006 subtest passes and no race reports.

Both duplicate-fuzzy groups passed under the race detector in a separate replay. All 102 subtests ran. The VM NativeConformance process uses the same VM and SOQL production sources as the final permission-only revision.

An earlier full-layout Apex attempt exceeded the unchanged two-second declaration-validation budget under CPU contention (2.938 seconds). On one dedicated CPU the pinned-base replays passed in 0.340 and 0.140 seconds, and the candidate passed in 0.200 and 0.590 seconds. The test and its declaration-validation implementation are byte-identical across revisions. The unsharded ordinary candidate rerun had a dedicated CPU and passed the same test in 1.120 seconds.

The pinned VM suite also failed `TestGlobalDescribeNeighborMatchesBase`. Separate base and candidate runs reproduced the exact full-suite diagnostic, including both describe digests (diagnostic SHA-256 prefix `ea9bee6a10cc4fb0`).

The first full Apex race attempt exceeded the same two-second wall budget (2.279 seconds). It reported no data race. With both Go processors on dedicated logical CPUs, the second attempt measured 2.004617 seconds against the same limit. Both binaries listed the same 70 tests through this check. An additional pinned-base race comparison completed 21 of those parents before yielding memory to the required full suites. The resumed host passed the gate in its full GOMAXPROCS=4 race run, as shown by the matching 188-parent checkpoint below.

In the first four one-CPU race diagnostics, the base passed twice and the candidate exceeded the validation limit twice (3.289 and 2.073 seconds). The package and test revisions were then compiled separately and their exact race binaries replayed in alternating order on the same physical CPU. All four attempts per revision passed. The median top-level test time was 0.800 seconds on the base and 0.925 seconds on the candidate. Normalized compiled instructions for the validation function matched.

The pinned VM package also exceeded the two-second composite alias removal budget after 2,071 of 6,000 removals. Focused runs of the unchanged test and removal implementation passed in 1.820 seconds on the base and 1.570 seconds on the candidate.

In the resumed unsharded candidate VM process, two canvas-scaling shapes exceeded their growth bounds under load. InstanceInteger paint grew 12.06× from 100,000 to 400,000 pixels against a 10× limit. StaticObject fill and paint grew 30.82× and 64.78× from 10,000 to 100,000 pixels against a 25× limit. Both shapes then ran at all three original sizes on one reserved CPU with GOMAXPROCS=1, alternating base, candidate, candidate, base. All eight shape replays passed. InstanceInteger paint grew 3.79–4.30× on the base and 4.03–4.21× on the candidate at the larger step. StaticObject paint grew 10.68–10.78× on the base and 9.98–11.11× on the candidate at the smaller step. The full-suite failures remain in that run's totals.

The final-source VM run completed all 5,171 registered tests in 4,534.130 seconds. The five failing parents were the feature inventory, the global-describe neighbor digest, the canvas-scaling gate and two disk-cache byte oracles. Separate pinned-base and candidate runs of `TestJSONParserDiskCachePayloadIdentity` and `TestValuePersistedCacheMatchesParent` both reproduced the full run's exact digests. The parser disk payload began `5d07dab95dcc7d99`, the value gob began `44685425f08834dc` and the value cache payload began `48c168e34148cca8`. The golden bytes and checks are identical to the base.

On the same resumed host, the unsharded VM package took 4,924.005 seconds on the base and 4,534.130 seconds on the candidate, a reduction of 389.875 seconds (7.9%). The two runs shared the host with Apex verification. Every baseline parent and subtest ran on the candidate. The only common outcomes that changed were the canvas-scaling parent and its two timing subtests discussed above. All 22 additions passed, including the two new differential test parents and 20 string-set scan subtests.

The second host's complete VM run took 17,033.837 seconds on the base and 15,311.120 seconds on the candidate (10.1% shorter). All 44,331 original parent and subtest names ran on both revisions. Of those, 44,330 recorded the same action. The unchanged two-second composite alias removal budget failed on the base and passed on the candidate. All 22 additions passed. Both revisions failed the same four inventory, neighbor and cache-byte checks. Three diagnostics matched byte for byte. The fourth matched after removing the nested Go test runner's elapsed time (0.01 and 0.02 seconds). The reported parser payload digest was identical.

The resumed VM race process exceeded the original one-second bounds in two bulk-operation tests. Both passed in the ordinary base and candidate suites. Partner account activation took 1.281 seconds in the loaded race run. Four isolated repeats on the exact race binaries, ordered base, candidate, candidate, base on two reserved CPUs, passed the activation and cancellation assertions. The two private-case sharing operations took 1.411 and 1.492 seconds in the loaded run. With the same reserved-CPU ordering, both operations exceeded the one-second limit on every base and candidate replay. The measured operation times spanned 1.020–1.365 seconds on the base and 1.116–1.357 seconds on the candidate. No race warnings accompanied these failures.

In the ordinary candidate Apex run, the API 67 `d6_w_s_star_40000` row of `TestRegexJavaDivergenceNativeAnonymousRows` hit the regex engine's two-second wall timeout before producing its captured stack-overflow result. On one reserved CPU the exact row passed twice on each revision. The complete family then passed all 2,176 subtests on both the base (32.45 seconds) and candidate (30.82 seconds), with the same production timeout and native assertions. The original loaded failure is retained in the package outcome.

The complete Apex NativeConformance process on the resumed host ran all 1,515 registered parents and 56,431 subtests. Its only failing parent was `TestSurfNativeConformance`. The `async_options/as03` row failed at APIs 62 and 67, propagating through both API parents and their family. The complete Surf family then ran independently on the pinned base (30.860 seconds) and the candidate (20.346 seconds). All three executions had the same 567 terminal names and actions, including 561 passes, and the same two native-versus-Glade diagnostic blocks byte for byte. Their diagnostic SHA-256 was `1ef1cec096c9b9f5c7d5ccca17b1425ccccb15ab73e44b54e4dcac033f4cee9f`.

The second host independently reproduced the same queueable-limit exception in the complete Surf family. The pinned and candidate runs took 24.44 and 27.69 seconds. Each of the two failing rows had diagnostic SHA-256 `253385c3425bfefc9b1e44fced59898069852c391a5a90e1ab4622a65cdadb35` in those runs and in the dedicated native suite. All three complete family outcomes had path-and-action digest `4fcb4c15f964fae4d1586c6d76c1a06f302a7c281ba200bc3258b6626a004b22`.

The full VM race run reached the two-second composite alias removal budget after deleting 2,265 of 6,000 entries. On two reserved CPUs, the exact base and candidate race binaries each passed both alternating replays and removed all 6,000 entries within the original limit. The same test passed in both ordinary package runs on this host.

The second host archived its repeat of the dedicated Apex NativeConformance suite after 1,480 parents and 55,313 subtests. Its only failing parent was the same Surf family. The resumed host had already completed the 1,515-parent selection with matching diagnostics. The complete result above comes from that run.

The local pinned Apex repeat ended at workspace reconnection after 1,685 parents and 100,113 subtests. The log had no package terminal event. The whole-package comparison uses the pinned and candidate runs on the resumed host.

The second host's complete VM race run took 44,294.432 seconds. All 5,168 tests registered by the race binary ran, all 22 new differential checks passed, and the detector emitted no data-race warning. The complete name-and-action digest was `9c61b91189287745127305b9bf7daec48c56e83d8b2bf625727126a7d5b27e59`. Four failing parents reproduced the same inventory and byte-oracle diagnostics as both ordinary VM runs after removing the nested Go runner's elapsed time. The other four failing parents were the partner activation, private-case sharing, composite alias removal and canvas timing checks. The five failing canvas shapes were InstanceInteger, StaticInteger, StaticObject, InstanceString and StaticString.

On one reserved CPU, four partner activation trials per revision passed all 10,000 rows and the cancellation assertion. The full private-case sharing test passed three of four trials on each revision. The base missed the one-second query budget once, and the candidate missed the update budget once. Earlier one-CPU trials sharing the core with whole-package tests failed the private-case parent four times on each revision. Partner activation passed four times on the base and three times on the candidate under that load.

On the second host, all five canvas shapes that exceeded a growth bound in the full race process passed on both exact race binaries in paired single-CPU runs. All ten replays measured 10,000, 100,000 and 400,000 pixels. Across the five shapes, the largest fill or paint ratios were 11.35× on the base and 10.67× on the candidate for the first step (25× limit), and 4.22× and 4.31× for the second (10× limit). The 6,000-entry composite alias removal check also passed four of four race replays per revision within its original two-second limit.

The 28,819.092-second VM race run completed its entire 5,168-parent registry with zero data-race warnings. Four failing oracle diagnostics matched the ordinary pinned-base and candidate runs. The parser diagnostic comparison excludes the nested Go runner's elapsed time. The three remaining failures were the unchanged partner activation, private-case sharing and composite alias removal timing checks. All 11 canvas scaling shapes passed under the race detector on this host.

The second host completed the ordinary candidate Apex package in 44,946.215 seconds. All 4,130 registered parents ran. Its only failing parent was the existing Surf async-options mismatch. The two complete candidate runs contained the same 231,693 parent and subtest names. Comparing the hashes of all name-and-action records confirmed that just two outcomes differed between hosts, the API 67 regex timeout row and its top-level parent. Both passed on the second host. The full digest on that host was `6d139bb62fc607692c91c47f31a7f4f89edd712a84ec8ff9c6f666737a77269d`. All 33 named candidate parents and 1,634 named subtests passed, with the same normalized digest as the pinned base.

All changed Go files and the full repository passed `gofmt -l`. The candidate uses Go's ordinary timeout for repository guard. Its first run reached that timeout after 600.574 seconds while several other processes shared its CPU.

## Initial base profiles

Other checks shared CPU during these initial isolated runs. The outcome digests also verify the four independently resumed baseline measurements below.

| Baseline test | Process seconds | Subtests | Result | Outcome digest¹ |
|---|---:|---:|---|---|
| TestB5B9FeatureAccessMatrixStaticNativeRoutes | 43.365 | 204 | pass | `df9a1c60680f2d8fc34029fa2374834b9d0b6774bc1b1035d37cfdd0b16ed0b1` |
| TestRecordTypeVisibilityNativeConformance | 72.343 | 16 | pass | `69f4e38d44cc49df55f48c8c1460d5741e47cdbe69250d2e0f06d7ed1ef73fcb` |
| TestPermissionSetResidualsNativeConformance | 46.077 | 78 | pass | `2ee44b20d34b8d23fbd0fea741ea0f3620bdfee0f09b4402ed9ea0c8bd8093f9` |
| TestChangeDataCaptureCoalescingNativeProjectAndVMAPIRoutes | 45.352 | 126 | pass | `935506f965c1b73cd6c70550d521411b5b0d4b99a67c31acb9fce4c9bd685138` |
| TestChangeEventGridNativeConformance | 39.857 | 57 | pass | `fe37b764a88afe6f69be84e0df080f8e9b45a396e15f34871fdad62612afadef` |
| TestLazyStandardSpreadParityFeaturesDescribe2 | 95.269 | 0 | pass | `8d670fb98a35f6d96d225c9ad7af272b3d2909cd5716bdd9aba6cdf92a0cf629` |
| TestAssetAttributeSetupNativeRoutes | 98.276 | 13 | pass | `3d9e961e3a16cf612c7a2f51c39fd3828275e13f52612e77bc008c64d4c493c0` |
| TestInnerTypeReceiverNativeConformance | 79.762 | 480 | pass | `49c70c3d780080a4df372b832f8d6e265e3173789b4a6b0c6ab578b10386c307` |
| TestDuplicateSaveBehaviorNativeRoutes | 102.181 | 298 | pass | `e38d1666491973b91374096803f15f32451aba154e870af601134144dce943ac` |
| TestB5B9FeatureTokenNativeRoutes | 72.837 | 90 | pass | `c5c502b9159a854fd736c7e0df021eb6d07578f27778efc1b29991895a106088` |
| TestDuplicateFuzzyPanelsNativeRoutes | 80.481 | 102 | pass | `5b97d16426c0a46a4ce09c3ac636ed3ed3377311c7aaf4bf672794c2c932c12b` |
| TestGridH3SavedPermissionInventoryNativeConformance | 112.564 | 14 | pass | `c028b0377856eda0332f6be46441618770b0a69c65610ab6654c10f0208957f8` |
| TestDescribeMapWriteIsolationProjectRoutes | 273.737 | 1 | pass | `435149fadabae31ff711bee13414d83bb01d2a2b268fc2487511832f07754633` |
| TestDescribeMapWriteIsolationProjectRoutes67 | 485.612 | 1 | pass | `4b3987936a46df38369d4958b8e304007a2409a4b80eeb8b45ace23e10604621` |
| TestDescribeMapWriteIsolationProjectRoutesNamespaced62 | 737.782 | 1 | pass | `c238d5bfb6f8c87b94f0460978a3bbfa8730ea9d96b147c1c5e1d4ded891a898` |
| TestDescribeMapWriteIsolationProjectRoutesNamespaced67 | 159.473 | 1 | pass | `c8f7a6dd5b483e37a9001f0b1a62efa6d19e8d64cba7356eeb39c465b4cc4a03` |
| TestChildSemiJoinMatrixNativeConformance | 55.066 | 148 | pass | `463611f20d21983fec94a75e9e836c45036ea59d0a667e9714a0daba6e8a091f` |
| TestEntityDefinitionSoslNativeConformance | 195.873 | 4 | pass | `c3db4f73285e7bd4dc77b192680ea8a1f6d62401a8d97594b612a335aab05801` |

¹ SHA-256 over sorted UTF-8 lines containing the full test name, a tab, the terminal Go test action, and a newline. The digest includes the top-level test.

## Resumed baseline profiles

Four additional isolated processes used Go 1.27.4, CGO and one Go processor on linux/amd64. Each ran the anchored test at the pinned base with CPU and heap profiling enabled. All four passed.

| Baseline test | Process seconds | Subtests | Result | Outcome digest¹ |
|---|---:|---:|---|---|
| TestDescribeMapWriteIsolationProjectRoutes67 | 122.506 | 1 | pass | `4b3987936a46df38369d4958b8e304007a2409a4b80eeb8b45ace23e10604621` |
| TestDescribeMapWriteIsolationProjectRoutesNamespaced62 | 131.284 | 1 | pass | `c238d5bfb6f8c87b94f0460978a3bbfa8730ea9d96b147c1c5e1d4ded891a898` |
| TestChildSemiJoinMatrixNativeConformance | 57.751 | 148 | pass | `463611f20d21983fec94a75e9e836c45036ea59d0a667e9714a0daba6e8a091f` |
| TestEntityDefinitionSoslNativeConformance | 174.775 | 4 | pass | `c3db4f73285e7bd4dc77b192680ea8a1f6d62401a8d97594b612a335aab05801` |

The duplicate scan accounted for 93.9% and 93.0% of sampled CPU time in the API 67 and namespaced API 62 describe-map replays. In the child semi-join matrix, org construction and runner setup each accounted for about 14%. EntityDefinition SOSL spent 78.7% in the full virtual schema view, including 70.1% hydrating its tables.

## Named replay outcomes on the resumed host

Every named replay passed. All normalized test-name and terminal-action digests matched the pinned base, including the parent and every subtest. Only the names of new top-level shard groups were folded back into their original family for this comparison.

| Test | Before (s) | After, all groups (s) | Longest after group (s) | Subtests before / after | Top-level before / after | Technique |
|---|---:|---:|---:|---:|---:|---|
| TestB5B9FeatureAccessMatrixStaticNativeRoutes | 43.365 | 51.124 | 19.320 | 204 / 204 | 1 / 3 | Profile and API shard groups |
| TestRecordTypeVisibilityNativeConformance | 72.343 | 29.154 | 28.751 | 16 / 16 | 1 / 1 | Frozen describe-token heap costs |
| TestPermissionSetResidualsNativeConformance | 46.077 | 54.852 | 17.787 | 78 / 78 | 1 / 4 | API and async/finish shard groups |
| TestChangeDataCaptureCoalescingNativeProjectAndVMAPIRoutes | 45.352 | 49.105 | 14.784 | 126 / 126 | 1 / 4 | API and CDC-method shard groups |
| TestChangeEventGridNativeConformance | 39.857 | 34.367 | 20.715 | 57 / 57 | 1 / 2 | API shard groups |
| TestLazyStandardSpreadParityFeaturesDescribe2 | 95.269 | 44.950 | 44.463 | 0 / 0 | 1 / 1 | Prune unrelated child-describe edges |
| TestAssetAttributeSetupNativeRoutes | 98.276 | 13.088 | 12.658 | 13 / 13 | 1 / 1 | Frozen describe-token heap costs and independent API replays |
| TestInnerTypeReceiverNativeConformance | 79.762 | 53.707 | 29.379 | 480 / 480 | 1 / 2 | API shard groups |
| TestDuplicateSaveBehaviorNativeRoutes | 102.181 | 55.758 | 33.258 | 298 / 298 | 1 / 2 | API shard groups |
| TestB5B9FeatureTokenNativeRoutes | 72.837 | 48.238 | 26.263 | 90 / 90 | 1 / 2 | Profile shard groups |
| TestDuplicateFuzzyPanelsNativeRoutes | 80.481 | 52.953 | 29.167 | 102 / 102 | 1 / 2 | Keep all residual-pin consumers in one group |
| TestGridH3SavedPermissionInventoryNativeConformance | 112.564 | 40.052 | 20.119 | 14 / 14 | 1 / 2 | API shard groups |
| TestDescribeMapWriteIsolationProjectRoutes | 273.737 | 7.399 | 7.144 | 1 / 1 | 1 / 1 | Indexed string-set coercion |
| TestDescribeMapWriteIsolationProjectRoutes67 | 122.506 | 8.533 | 8.424 | 1 / 1 | 1 / 1 | Indexed string-set coercion |
| TestDescribeMapWriteIsolationProjectRoutesNamespaced62 | 131.284 | 8.247 | 8.118 | 1 / 1 | 1 / 1 | Indexed string-set coercion |
| TestDescribeMapWriteIsolationProjectRoutesNamespaced67 | 159.473 | 6.341 | 6.171 | 1 / 1 | 1 / 1 | Indexed string-set coercion |
| TestChildSemiJoinMatrixNativeConformance | 57.751 | 26.443 | 12.904 | 148 / 148 | 1 / 2 | Frozen per-API fixture and runner, private VM per row |
| TestEntityDefinitionSoslNativeConformance | 174.775 | 27.609 | 27.136 | 4 / 4 | 1 / 1 | Hydrate only the EntityDefinition records for SOSL |

The named set ran 1,652 tests on the base and 1,667 on the candidate, including 1,634 subtests on each. The added top-level tests are independently schedulable. Before times use the saved per-test baseline profiles, with the four one-processor measurements above where available. Candidate timings use Go 1.27.4, CGO, one Go processor, CPU and allocation profiles, and a separate process for each family or supplementary group. The final inner-type receiver control used the original initializer without profiling. The all-groups column sums Go's package elapsed times. The longest group uses the wall-clock interval between the JSON run and pass events, including parallel children. Actual eight-shard wall time also depends on the other tests assigned to each shard.

The additional inner-type receiver project cache took 55.468 seconds. The uncached control passed all 480 subtests in 53.707 seconds. The final implementation retains the API shard split and drops the cache. The static feature-access document-generation group took 38.021 seconds before dividing the API range at 65. The longest of its two groups then took 15.972 seconds. The gift group took 19.320 seconds.


## Fresh verification from the resumed branch

The prepared-index checkout at `dca11110b217e7dd2a02bc3f2fb3b661802ddf6c` passed `gofmt -l .` (zero files), `go build -p 2 ./...` and `go vet -p 2 ./internal/apextest ./internal/vm ./internal/soql`. On this host the full unfiltered Apex baseline and the full prepared-index Apex race invocation are separate processes, each using one logical CPU and the original test selection. The race invocation on this host started independently of the other host’s queued replay.

Fresh focused checks on the prepared-index source passed all nine VM equivalence and child-describe parents with 31 subtests, the SOQL EntityDefinition differential with four subtests, and all 13 Apex shard parents with 15 subtests. Their terminal package times were 111.291, 0.157 and 11.841 seconds, respectively. The shard checks included `TestShardPartitionMatchesUnshardedTestSet`.

A fresh anchored CPU and heap profile of `TestLazyStandardSpreadParityFeaturesDescribe2` passed in 108.805 seconds on the base and 57.119 seconds on the branch (1.90×), with one parent and zero subtests on both sides. The sorted name-and-action digest matched the original baseline profile. With the same two-CPU affinity, child relationship enumeration accounted for 77.44 sampled CPU seconds on the base and 28.71 on the branch. The branch spent 5.62 of those seconds selecting candidate children, 5.74 retrieving or preparing their definitions, and 8.70 checking whether their relationships can target the requested parent.

On one dedicated logical CPU, the ordinary SOQL baseline passed in 565.918 seconds (499 parents passed, two skipped, 2,002 subtests passed). The first ordinary candidate attempt reached the default ten-minute timeout during `TestLocaleTextCollationNativeRows`, with 126 parents and 783 subtests passed and one parent skipped. Its terminal package time was 605.940 seconds. The fresh candidate repository guard also reached its default timeout (602.024 seconds) inside the public-data scan. The isolated baseline public-data guard reached the same timeout (601.500 seconds). Linux reported 70% aggregate CPU steal in a five-second sample during the timeout investigation. The timed-out runs provide no complete wall-time comparison.

In the feature-describe workload the physical plan contained 5,404 children and one unconditional candidate. Across 688 sampled parent calls the VM also considered 805 to 5,449 cached definitions, including cache keys with no physical child. The revised VM indexes the relationship targets of its own published definitions and updates the index on subsequent preparations. It retains the existing raw candidates, sorting and full-scan fallbacks. Seven differential and golden tests passed with 11 subtests. The new differential compares ordered results against a full walk for a namespace alias, a Unicode fold and a definition published after index construction.

In adjacent profiled runs on the same two CPUs, `TestLazyStandardSpreadParityFeaturesDescribe2` took 183.251 seconds with the prepared-target index and 460.237 seconds on the resumed branch without that index (2.51×). Both ran one parent with no subtests and passed the eager/lazy parity assertion. This comparison measures the incremental change on the resumed branch.

The indexed repeat passed in 171.390 seconds, immediately after the 460.237-second control. Sampled CPU under the child-relationship describe call fell from 209.97 to 23.43 seconds. The allocation profiles estimated 17,606,461 objects and 3,170,596,657 bytes on the control versus 11,849,048 objects and 2,534,260,002 bytes with the index (32.7% fewer objects and 20.1% fewer bytes).

<!-- paired package verification starts -->

### Package replays on the matched-profile host

Each row uses the terminal package event from one Go JSON stream. Times are in seconds. The ordinary packages run unsharded. Apex and VM use an unlimited Go test timeout. SOQL and the repository guard use the default timeout. A partial registry counts the parents with terminal events before the process ended. Go race warnings count detector warnings emitted in that stream.

| Run | Package result | Wall s | Parents finished/selected | Parents pass/fail/skip | Subtests pass/fail/skip | Go race warnings |
|---|---|---:|---:|---:|---:|---:|
| Updated Apex, NativeConformance | fail | 22443.038 | 1515/1515 | 1514/1/0 | 56426/5/0 | 0 |
| Pinned VM, ordinary | fail | 18604.354 | 5169/5169 | 5156/5/8 | 39152/8/2 | 0 |
| Pinned SOQL, ordinary | pass | 565.918 | 501/501 | 499/0/2 | 2002/0/0 | 0 |
| Pinned SOQL, ordinary repeat | pass | 73.530 | 501/501 | 499/0/2 | 2002/0/0 | 0 |
| Updated SOQL, ordinary | fail, partial registry | 605.940 | 127/502 | 126/0/1 | 783/0/0 | 0 |
| Updated SOQL, ordinary repeat | pass | 51.396 | 502/502 | 500/0/2 | 2006/0/0 | 0 |
| Updated SOQL, race | fail, partial registry | 603.710 | 127/502 | 126/0/1 | 678/0/0 | 0 |
| Updated SOQL, race repeat | pass | 278.730 | 502/502 | 500/0/2 | 2006/0/0 | 0 |
| Pinned public-data guard | fail, partial registry | 601.500 | 0/1 | 0/0/0 | 0/0/0 | 0 |
| Pinned public-data guard repeat | fail | 268.796 | 1/1 | 0/1/0 | 0/0/0 | 0 |
| Updated repository guard | fail, partial registry | 602.024 | 56/114 | 56/0/0 | 3378/0/0 | 0 |
| Updated repository guard repeat | fail | 125.325 | 114/114 | 113/1/0 | 3530/0/0 | 0 |

A Go syntax-tree comparison covered all 12 changed Apex family test files. Each of the 158 direct calls on `t` to `Error`, `Errorf`, `Fail`, `FailNow`, `Fatal` or `Fatalf` retained its full argument list in the same file, including repeated calls. The updated files contain 163 such calls. The nearest enclosing check also matched for 156. ChangeEventGrid names `50+i` as `major` before validating the same API number. Duplicate-fuzzy checks each residual against the union of the private route usage maps after the workers finish. The only changed file under any `testdata` directory is the Apex shard duration table.

### Complete local Apex and VM outcome fingerprints

Parentheses give the number of failing subtests under each parent. The SHA-256 covers every sorted test name and terminal action.

| Completed selection | Parents and subtests | Failing parents | SHA-256 |
|---|---:|---|---|
| Pinned VM, ordinary | 44,331 | `TestCanvasFieldScaling` (8), `TestChildRelationshipFilterFeatureListIsComplete`, `TestGlobalDescribeNeighborMatchesBase`, `TestJSONParserDiskCachePayloadIdentity`, `TestValuePersistedCacheMatchesParent` | `c9bef72d47fd100ac5c3b65a584c0897383c50c73dcd25d9b1f87366ecf6b364` |
| Updated Apex, NativeConformance on two CPUs | 57,946 | `TestSurfNativeConformance` (5) | `925b5b79bb3fb93bb7b2d38b5f49d48b94582a35f44e7bf0537ae671169614aa` |

### Independent whole-package Apex baselines

Two other performance reports in this repository preserve complete unsharded runs at the same pinned base, `9326426a6066830ecba3253f7d311f67eb6f7d2b`. Each run completed all 4,115 parents and 227,563 subtests. The sole failing parent was `TestSurfNativeConformance`. The two captured async-options rows failed at API 62 and 67. These are timings from independent hosts.

| Source report | Go package wall s | Parents pass/fail/skip | Subtests pass/fail/skip |
|---|---:|---:|---:|
| `perf-audit/FOLLOWUP-apextest-long-poles.md` at `b9907bc04c0e9cdc4a2f36e75d6a97b106c9966c` | 30,793.975 | 4099/1/15 | 227558/5/0 |
| `perf-audit/FOLLOWUP-apextest-conformance.md` at `363b092300519cd6c86cfc758ccbd7f15788fe58`, paired four-CPU host | 28,170.046 | 4099/1/15 | 227558/5/0 |

The second report also records a 24,631.529-second run with an 8 GiB Go memory limit. Its paired four-CPU run gives SHA-256 `8ca1cece4f70653569b83db6b45ffafe62bee4c86fc8b012d33a58b60052a618` over all 231,678 terminal names and actions.

The complete `TestSurfNativeConformance` family in the prepared-index NativeConformance run matched a fresh pinned-base replay. All 567 terminal names and actions matched, including the five failing subtests under `async_options` at APIs 62 and 67. All 8 diagnostic lines and their owning test names matched in order after excluding Go's run and timing banners. The terminal digest was `4fcb4c15f964fae4d1586c6d76c1a06f302a7c281ba200bc3258b6626a004b22`.

Both checkouts listed their complete `-race` registries with `go test -race -count=1 -list ^Test`. Every original parent remained in the same relative order. Apex added the 15 scheduling parents. VM added the three differential parents for string sets, heap pricing and prepared child relationships.

| Race registry | Pinned parents | Updated parents | Pinned SHA-256 | Updated SHA-256 |
|---|---:|---:|---|---|
| apextest | 4,115 | 4,130 | `d01da0689403270da3e96127c3a6e4659ef6008b740e857f770f6d5bc4cff0ff` | `c3d815b24a7273a0a60117d8002765633ac06dbaf208063e37c492cb3edaa213` |
| vm | 5,166 | 5,169 | `e340f82239fc27f8c583a257b75e241a0ed294fc20101f43951b08d8d359284f` | `eb2b0e7fe2cc594aa16a1bc66ed7d238eadd2e80e7743fa25501f953a8812226` |

### Race controls for field scanning and file digests

The pinned base and prepared-index revision ran the same 12 Apex parents, in base, updated, updated, base order on one logical CPU. All eight subtests passed in each replay. Both field-scan allocation assertions and the file-digest allocation assertion failed on every run. The other eight parents passed throughout. The disk-hit read-count assertion failed on both base runs and passed on both updated runs. No replay emitted a race-detector warning.

| Revision and run | Package s | Dotted allocations (limit 450) | Field lookup allocations (limit 500) | Digest bytes/file (limit 8,192) | Disk read-count result |
|---|---:|---:|---:|---:|---|
| Pinned 1 | 25.632 | 681 | 828 | 9,365 | fail |
| Updated 1 | 18.855 | 693 | 807 | 9,514 | pass |
| Updated 2 | 26.441 | 709 | 807 | 8,873 | pass |
| Pinned 2 | 23.742 | 690 | 797 | 10,184 | fail |

The prepared-index Apex NativeConformance run finished in 22,443.038 package seconds. All 57,946 terminal paths and outcomes matched the earlier completed native selection, including 1,514 passing parents, 56,426 passing subtests and the Surf failures reproduced on the pinned base. The VM race process then moved from CPUs 2 and 3 to reserved CPUs 0 and 2, keeping two Go processors. A second local ordinary Apex replay was queued behind the VM race. The other host continued its unsharded ordinary suite.

The complete one-CPU Apex ordinary run on the prepared-index source finished in 34,575.989 package seconds. It ran all 4,130 parents and 227,563 subtests. Its two failing parents were `TestRunPerfCountersReportAssemblyAndHistoryApply` and `TestSurfNativeConformance`, both reproduced on the pinned base. After that terminal result, the optional second local ordinary replay retired before invoking Go. The independent unsharded one-CPU ordinary comparison remains scheduled behind its pinned control.

### Balanced repeats for families below the twofold target

The order was base, all updated groups, all updated groups in reverse order, then base. The repeats used the same pair of logical CPUs and collected a CPU and heap profile per process. All subtest paths and outcomes matched for each repetition. The speedup divides the sum of the two base measurements by the sum of the two longest-group measurements.

| Family | Base runs s | Updated longest runs s | Updated group sums s | Speedup | Subtests before/after |
|---|---:|---:|---:|---:|---:|
| `TestAssetAttributeSetupNativeRoutes` | 91.286 / 142.187 | 24.392 / 25.159 | 24.392 / 25.159 | 4.71× | 13/13 |
| `TestChangeEventGridNativeConformance` | 75.849 / 51.537 | 40.351 / 22.401 | 68.393 / 36.154 | 2.03× | 57/57 |
| `TestDuplicateFuzzyPanelsNativeRoutes` | 85.392 / 114.898 | 66.258 / 58.849 | 112.097 / 99.371 | 1.60× | 102/102 |
| `TestDuplicateSaveBehaviorNativeRoutes` | 75.776 / 79.605 | 54.972 / 92.590 | 96.372 / 145.053 | 1.05× | 298/298 |
| `TestGridH3SavedPermissionInventoryNativeConformance` | 51.144 / 67.863 | 32.214 / 30.700 | 56.367 / 57.825 | 1.89× | 14/14 |
| `TestPermissionSetResidualsNativeConformance` | 122.406 / 95.232 | 47.368 / 48.241 | 114.015 / 129.247 | 2.28× | 78/78 |

### Duplicate-save worker comparison

Both API groups ran on the updated source with two Go processors on the same two logical CPUs. The Go parallel-test setting selected one or two concurrent projects. Each round preserved all 298 subtests and collected separate CPU and heap profiles for each API.

| Round | Project workers | Longest API group s | Both API groups s |
|---:|---:|---:|---:|
| 1 | 1 | 62.766 | 108.829 |
| 2 | 2 | 51.030 | 93.032 |
| 3 | 2 | 66.365 | 110.011 |
| 4 | 1 | 115.745 | 189.904 |

Across the two rounds per setting, two workers reduced the sum of the longest API-group times from 178.511 to 117.395 seconds (34.2%). Both adjacent comparisons exceeded the 10% cutoff. The family retains two private project workers and its API split. The complete baseline-to-updated family measured 1.05× in this host’s balanced series, 1.28× in its initial sweep, and 2.47× in the other host’s adjacent comparison.

### Six-parent child relationship benchmark

`BenchmarkDescribeChildRelationshipsSpread` clones one VM and looks up six parents per operation. Each process measured three operations with `-benchmem` on the same two logical CPUs. The reverse-order pair overlapped the start of the full Apex NativeConformance run.

| Revision in run order | Seconds/op | Bytes/op | Allocations/op |
|---|---:|---:|---:|
| Pinned base | 2.630 | 222,996,560 | 1,938,346 |
| Updated | 2.935 | 224,129,346 | 1,992,869 |
| Updated | 2.343 | 224,525,562 | 1,992,973 |
| Pinned base | 3.132 | 223,057,104 | 1,938,368 |

<!-- paired package verification ends -->

## Verification of the prepared child relationship index

On the prepared-index revision, `go build -p 2 ./...` and vet on the three touched packages passed. The seven child-pruning and prepared-index differential parents and their 11 subtests passed under the race detector in 145.804 seconds. The complete repository guard took 117.466 seconds, passing 113 parents and 3,530 subtests. Its sole failing parent, `TestPublicReleaseData`, emitted the same 38 redacted diagnostics as the pinned base. The SHA-256 of the sorted diagnostic output was `d8c6c812cecfedaa091349b4f87b84a98083b8d238e30a7a5f45c3892f852d04` on both revisions.

## Named profiles with the prepared child relationship index

All 33 updated-source parents and 1,634 subtests passed. Mapping the split parents back to the 18 base families reproduced every pinned per-family digest. Each candidate parent ran with its own anchored name, CPU profile and memory profile. The 33 updated profile processes took 385.517 seconds in total. The baseline column uses the earlier reserved two-CPU measurements, except for feature-describe, which uses its adjacent pinned-base profile. The updated processes used the same Go processor count and fixed two-CPU affinity while sharing host capacity with the earlier unsharded race run.

In the adjacent pinned-base and updated-source profiles on this host, `TestLazyStandardSpreadParityFeaturesDescribe2` took 68.211 and 14.124 seconds respectively (4.83×). Each process passed one parent and zero subtests.

The updated Apex binary listed the same 4,130 parents in the same order as the pre-index binary. All 13 Apex shard tests and their 15 subtests passed. All 20 cishard tests and 41 subtests also passed.

| Test | Base s | Updated longest group s | Updated group sum s | Subtests before/after | Technique |
|---|---:|---:|---:|---:|---|
| `TestB5B9FeatureAccessMatrixStaticNativeRoutes` | 48.314 | 9.802 | 28.402 | 204/204 | Independent projects run two at a time, grouped by profile and document-generation API range. |
| `TestRecordTypeVisibilityNativeConformance` | 88.242 | 13.604 | 13.604 | 16/16 | Immutable describe-map heap pricing and independent route workers. |
| `TestPermissionSetResidualsNativeConformance` | 63.519 | 13.535 | 48.134 | 78/78 | Group by API and captured class, balancing flow and access probes with async and finish cases. Each group owns its project. |
| `TestChangeDataCaptureCoalescingNativeProjectAndVMAPIRoutes` | 38.734 | 10.407 | 39.444 | 126/126 | Independent API and method groups. Each disk replay keeps its original cold and warm sequence. |
| `TestChangeEventGridNativeConformance` | 49.948 | 17.057 | 26.802 | 57/57 | Separate captured API ranges at API 60, with shared VM heap pricing. The parallel test experiment was dropped. |
| `TestLazyStandardSpreadParityFeaturesDescribe2` | 68.211 | 14.124 | 14.124 | 0/0 | Index the relationship targets of prepared definitions within each VM and retain the full-walk fallback. |
| `TestAssetAttributeSetupNativeRoutes` | 83.627 | 8.166 | 8.166 | 13/13 | Independent saved-test projects run two at a time. |
| `TestInnerTypeReceiverNativeConformance` | 83.146 | 14.394 | 27.815 | 480/480 | Independent API tests run two capture rows at a time. Each cold run precedes its warm run. |
| `TestDuplicateSaveBehaviorNativeRoutes` | 58.947 | 15.692 | 30.706 | 298/298 | Independent API tests run two group projects at a time. |
| `TestB5B9FeatureTokenNativeRoutes` | 52.957 | 15.695 | 28.252 | 90/90 | Independent captured profiles run two project routes at a time. |
| `TestDuplicateFuzzyPanelsNativeRoutes` | 63.105 | 18.239 | 34.292 | 102/102 | Group by presence of pinned methods. Two independent projects run at a time. All pin consumers share one final inventory check. |
| `TestGridH3SavedPermissionInventoryNativeConformance` | 50.751 | 12.679 | 23.224 | 14/14 | Group the captured saved-test APIs at version 60. Each test runs two private projects at a time. |
| `TestDescribeMapWriteIsolationProjectRoutes` | 141.060 | 5.516 | 5.516 | 1/1 | Index plain strings during set coercion and reuse immutable heap prices. |
| `TestDescribeMapWriteIsolationProjectRoutes67` | 154.522 | 5.307 | 5.307 | 1/1 | Index plain strings during set coercion and reuse immutable heap prices. |
| `TestDescribeMapWriteIsolationProjectRoutesNamespaced62` | 178.045 | 5.688 | 5.688 | 1/1 | Index plain strings during set coercion and reuse immutable heap prices. |
| `TestDescribeMapWriteIsolationProjectRoutesNamespaced67` | 177.691 | 5.776 | 5.776 | 1/1 | Index plain strings during set coercion and reuse immutable heap prices. |
| `TestChildSemiJoinMatrixNativeConformance` | 68.263 | 10.130 | 18.377 | 148/148 | Independent API tests reuse their frozen config-only project. Each anonymous row gets a private VM and org. |
| `TestEntityDefinitionSoslNativeConformance` | 184.327 | 21.888 | 21.888 | 4/4 | Build only the private EntityDefinition table used by SOSL. The original four-route test runs in one process. |

## Package results on the prepared-index revision

These package results use the complete selections from the checkout at `dca11110b217e7dd2a02bc3f2fb3b661802ddf6c`. Each test binary listed its registered parents. The recorded counts and digests cover every terminal event from those parents.

| Run | Package result | Wall s | Top-level pass/fail/skip | Subtest pass/fail/skip | Terminal name/action digest |
|---|---|---:|---:|---:|---|
| VM ordinary | fail | 4086.043 | 5160/4/8 | 39180/0/2 | `4ff3b5a05ce87b722a1f00ec9255e39b9870532feba6ffc9b7a1f09f8cf2b472` |
| Apex ordinary | fail | 34575.989 | 4113/2/15 | 227558/5/0 | `c9271da10b5f5c0a0a3678c9a57f45afb75268b8db8ecd557416b6faef88d810` |
| Apex NativeConformance (two-CPU host) | fail | 22443.038 | 1514/1/0 | 56426/5/0 | `925b5b79bb3fb93bb7b2d38b5f49d48b94582a35f44e7bf0537ae671169614aa` |
| SOQL ordinary | pass | 29.036 | 500/0/2 | 2006/0/0 | `be5de1b94b646b763d8fff62db16bedc5a49be0ac23108602fa213164e4abe66` |
| SOQL race | pass | 146.584 | 500/0/2 | 2006/0/0 | `be5de1b94b646b763d8fff62db16bedc5a49be0ac23108602fa213164e4abe66` |
| SOQL NativeConformance | pass | 11.508 | 6/0/0 | 22/0/0 | `38b267c2e9f2347f147c967a4927ae323f8d1c8de464660b0e3bb4fce9aaf72d` |
| VM NativeConformance | pass | 519.660 | 97/0/0 | 4091/0/2 | `f1b6d996d86d7510de28ce35722dad746bafeae2aabf256e22ad6347d624ae3a` |

Adjacent two-CPU measurements of `TestPermissionSetResidualsNativeConformance` on the prepared-index revision varied between hosts. The baseline and longest group took 45.853 and 16.694 seconds on this host (2.75×), and 144.287 and 94.637 seconds on the independent host (1.52×). All four candidate groups together took 58.537 and 225.473 seconds respectively. The scheduler improvement exceeded 10% on both hosts and reached 2× on one. Every group passed, and all 78 normalized child names and terminal actions matched the pinned base.

## Adjacent rechecks of below-target measurements

For each family below 2× in the independent host sweep, the recheck host ran the pinned base and every prepared-index group on the same two logical CPUs. Each invocation produced CPU and heap profiles. All normalized names and terminal outcomes matched in each comparison. The table retains both hosts’ measurements.

| Family | Independent base s | Independent longest s | Independent speedup | Recheck base s | Recheck longest s | Recheck group sum s | Recheck speedup | Subtests |
|---|---:|---:|---:|---:|---:|---:|---:|---:|
| `TestPermissionSetResidualsNativeConformance` | 144.287 | 94.637 | 1.52× | 45.853 | 16.694 | 58.537 | 2.75× | 78 |
| `TestChangeEventGridNativeConformance` | 107.892 | 101.857 | 1.06× | 36.129 | 17.811 | 30.141 | 2.03× | 57 |
| `TestAssetAttributeSetupNativeRoutes` | 162.712 | 97.811 | 1.66× | 44.267 | 9.793 | 9.793 | 4.52× | 13 |
| `TestDuplicateSaveBehaviorNativeRoutes` | 137.690 | 107.641 | 1.28× | 50.164 | 20.312 | 39.941 | 2.47× | 298 |
| `TestDuplicateFuzzyPanelsNativeRoutes` | 138.459 | 85.959 | 1.61× | 50.010 | 19.997 | 36.980 | 2.50× | 102 |
| `TestGridH3SavedPermissionInventoryNativeConformance` | 68.866 | 105.885 | 0.65× | 32.723 | 14.517 | 26.635 | 2.25× | 14 |

Three matched ChangeEventGrid pairs on the recheck host measured 36.129 / 17.811, 34.834 / 17.437, 34.723 / 16.642 seconds (base / longest candidate group). The order of the revisions alternated, and all three comparisons matched the same 57 subtests. The median pair speedup was 2.03×.

The prepared-index checkout ran all three SOQL selections with the default Go test timeout. Each process used two Go processors and the same CPU pair. The full race process emitted 0 race-detector warnings.

The same two-CPU host ran the entire ordinary SOQL package on the base and prepared-index revision with the default test timeout, taking 29.005 and 29.096 seconds. All 2,503 baseline terminal paths retained their outcomes. The added differential parent and all four of its subtests passed.

The full pre-index Apex race invocation completed `TestRegexJavaDivergenceNativeAnonymousRows` in 72.570 seconds. Its 2,177 terminal names and actions and all 30 diagnostic output lines matched the pinned-base race replay and the isolated pre-index race replay, including the same six timeout rows. On the prepared-index revision, the full ordinary package passed the same parent and all 2,176 subtests in 29.870 seconds. Those ordinary and race runs used the original two-second regex budget.

The full one-CPU ordinary Apex run reached the original `TestRunPerfCountersReportAssemblyAndHistoryApply` assertion with `HistoryApplyNS=0` and `ReportAssemblyNS=1001`. Four replays of the complete 11-parent `TestRunPerfCounters` family used the same CPU affinity. With `GOMAXPROCS=1`, the pinned base and prepared-index revision each passed 10 parents and failed the same history counter. With `GOMAXPROCS=2`, both revisions passed all 11. The runner caps requested test parallelism at `GOMAXPROCS`. Its runner, timing counters and assertion files are unchanged from the pinned revision.

### Source-read counts under race instrumentation

The pre-index unfiltered Apex race run passed the priming case, the disk-backed case, the one-hit check and the zero-miss check in `TestDiskRuntimeHitHashesEachRecentInputOnce`. Its read-count assertion failed at 7.14 seconds. Five sources and five metadata companions were each read twice. The full prepared-index ordinary run passed the same test in 1.24 seconds.

The pinned and pre-index race binaries each ran all eight request-read tests together twice, in base/candidate/candidate/base order on the same logical CPU with four Go processors. The other seven parents and both subtests passed every time. The disk-read outcomes in run order were pass, fail (4), pass, fail (1). Parentheses give the number of files read twice.

| Exact race binary | Four additional single-test outcomes in run order | Matches to the ten-file unfiltered diagnostic |
|---|---|---:|
| Pinned base | fail (6), fail (5), fail (10), fail (4) | 1 |
| Pre-index revision | fail (1), fail (10), pass, pass | 1 |

Both binaries exhibited the read-count failure and also passed it in the eight-parent replays. The assertion, disk-cache setup, request runner and file-validation clock are byte-identical across the base and the prepared-index revision. The test uses the real validation clock, whose probe proof lasts one second.

In the unfiltered prepared-index ordinary Apex run, all 567 terminal names and outcomes in `TestSurfNativeConformance` matched the pinned ordinary and race replays. The two queueable-limit rows at API versions 62.0 and 67.0 emitted the same eight diagnostic lines, compared separately by row. The four enclosing groups accounted for the other failure events. The complete family name/action digest was `4fcb4c15f964fae4d1586c6d76c1a06f302a7c281ba200bc3258b6626a004b22`.

Apex ordinary failing parents on the prepared-index revision included `TestRunPerfCountersReportAssemblyAndHistoryApply`, `TestSurfNativeConformance`.

The one-CPU prepared-index VM package completed in 4,086.043 seconds. All 5,172 registered parents produced outcomes. Of the 39,182 subtests, 39,180 passed and two skipped. All four failing parents also failed in a focused pinned-base replay on this host. The diagnostics were byte-identical for three parents. For `TestJSONParserDiskCachePayloadIdentity`, the only differing field was the elapsed time in the nested Go test banner. Its assertion location and both payload hashes matched.

## Complete pre-index Apex race verification

The unfiltered process completed in 119,864.198 seconds with package outcome `fail`. All 4,130 registered parents produced terminal events. Top-level pass/fail/skip counts were 4109/6/15, and subtest counts were 227552/11/0. The race detector emitted 0 warnings. The digest of all terminal names and actions was `fdde22d58dacdb99eac644d4b44d140aac5cadcf1373608644198ff258990548`. Failing parents were `TestCurrentFileDigestAllocationBudget`, `TestDiskRuntimeHitHashesEachRecentInputOnce`, `TestFieldScanDottedReferenceAllocationBudget`, `TestFieldScanPreservesLookupSpellingAndPrecedence`, `TestRegexJavaDivergenceNativeAnonymousRows`, `TestSurfNativeConformance`. The 567 Surf outcomes and the eight diagnostic lines from its two failing API rows matched the pinned ordinary and instrumented controls.

The subsequent origin tree at `799485a2383d273740884139095238631ae54833` includes release-planner changes, stronger duplicate-scan and hydration-write assertions, and accompanying VM and SOQL changes. The checkout for its verification was reconstructed from the 13 matching Git blob identities on top of the last fetched ancestor. Its Git tree is `265bd03d906da556b5cde8bc6cfd9e0b8ca90060`. The earlier package tables retain their tested revisions.

The early local backup race run for `dca11110b217e7dd2a02bc3f2fb3b661802ddf6c` completed 40 parents and 1,121 subtests in its recorded prefix before the origin source update superseded it. All passed. The terminal name/action digest of that prefix was `e904f6af78414aea3c5b9848e0da9a08f80a91f13f1869eaf6bcc3106688f50d`. The replacement invocation runs the entire Apex race registry on the verified `799485a2383d273740884139095238631ae54833` tree from the start. The source-update checkout passed repository-wide formatting, the pinned-base diff check and `go build -p 2 ./...`.

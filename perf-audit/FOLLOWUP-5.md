# Local CLI and VM test executable reuse

**Keep the source runner. Delivered saving per full local gate is 0 s.** A verified binary missed a newly registered failing test at the same revision. On timeout the shared runner also lost the package-level JSON failure.

At `9d77076758377cf45f1b860faf714e849daa2991`, ten warm pairs alternated which route ran first. Both used Go 1.27.4, Linux/amd64, CGO enabled, GOMAXPROCS=2 and the lane's `-trimpath`. Time includes process startup and every consumer checksum. Other processes shared the four-CPU quota.

| Discovery | Ordered tests | Source median | Verified median | Benchstat | One producer | Binary bytes |
|---|---:|---:|---:|---:|---:|---:|
| CLI | 1,090 | 12.708 s | 2.189 s | −82.77%, p < .001 | 13.357 s | 214,963,648 |
| VM | 5,155 | 12.106 s | 2.556 s | −78.88%, p < .001 | 21.789 s | 224,118,344 |

Reproduce discovery with `go test -vet=off -trimpath -list '^Test' ./internal/PACKAGE`. Produce with `python3 scripts/ci-test-binary.py build "$DIR" test ./internal/PACKAGE`, then pass the same test arguments to `CI_TEST_BIN_DIR="$DIR" python3 scripts/ci-test-binary.py test`.

Separate discovery profiles used a measurement-only build of the pinned Go driver to collect exit-time `runtime.MemStats`. CLI used 204.6 → 170.8 MB and 1,085,335 → 458,603 allocations. VM used 323.4 → 149.3 MB and 2,796,602 → 515,367 allocations. The verified figures sum the two Go commands. Python, link and test processes are outside those counts. Separate warm links with linker CPU and memory profiles sampled 5.90 CPU s, 334.81 MiB and 1.47 million allocated objects for CLI, and 5.06 CPU s, 322.60 MiB and 1.19 million objects for VM. Verified consumers invoked zero linkers.

## Equivalence checks

Compared stdout and stderr byte for byte and checked exit status. Both ordered registries matched. Raw discovery differed in the package footer. With `-json -vet=off -trimpath -timeout=30m` and counts 1 and 2, `TestRedirectedCacheOracleBinaryDefaultsToCurrent` emitted 8/7 and 12/11 source/shared events. `TestValuePersistedCacheMatchesParent` emitted 11/10 and 18/17. All four comparisons preserved ordered terminal verdicts. The verified runner lost Go's package summary output event in each case.

In a disposable committed module, `TestOrdered` ran two named subtests twice, `TestFailure` called `t.Fatal`, and an empty selection exercised the no-tests diagnostic. All three complete stdout comparisons differed and stderr matched. On failure the source runner emitted the test process's `FAIL` line and Go's package failure line. The shared wrapper emitted only the first. A nested `TestTimeout/blocked` slept past a 200 ms timeout. Both commands exited 1 with identical stderr. The source JSON ended with a package failure. The verified JSON ended with the subtest failure and contained zero package terminal events. CLI shard 1 reproduced this distinction with the lane's 30-minute timeout.

After producing the binary, add an uncommitted `TestNewRegistration` that calls `t.Fatal`. Source discovery listed it and selecting it exited 1. The verified binary omitted it and exited 0. Adding an undefined reference then produced build diagnostics only on the source route. A failed producer removed the manifest, after which discovery returned 2 through the helper and 1 through Go. A Linux probe, `TestImage`, opened its own ELF file and asserted that `.debug_info` was absent. Ordinary testing passed. The unmodified producer and a `go test -o` reuse trial both failed. The adversarial fixture existed only in the experimental checkout.

## Full shard commands

Each route ran the ordinary local shard command with the runner's shard counts, package inventory, empty history, selection checks, per-test flags, JSON renderer and result validators. CLI and VM ran concurrently on separate pairs of CPUs. Shards within a package ran serially. The table uses one complete wrapper invocation per cell. Two initial source wrappers lost their supervisors during a terminal disconnect. Their test processes hit the 30-minute timeout and both validators rejected the saved streams. The shard 0 source times below are uninterrupted repeats.

| Shard | Selected | Source wall | Verified wall | Source / verified guard |
|---|---:|---:|---:|---|
| CLI 0 | 543 | 1,751.423 s | 1,471.431 s | Rejected skips / rejected skips |
| CLI 1 | 543 | 1,815.407 s | 1,812.085 s | Timeout / timeout |
| VM 0 | 1,719 | 1,821.096 s | 1,644.254 s | Timeout / pass |
| VM 1 | 1,718 | 1,197.974 s | 1,204.044 s | Pass / pass |
| VM 2 | 1,718 | 1,821.457 s | 1,816.240 s | Timeout / timeout |

All five pairs had byte-identical validated discovery, planner output, ordered selections and chunk regexes. Every raw discovery and JSON event stream differed. Both CLI 0 guards rejected skips in `TestCPURiskLateJUnitAliasPreservesFirstReport` and `TestLocalServersSoak`. Both CLI 1 runs recorded a `TestDocumentedApexExamples` failure. Both VM 2 runs recorded a `TestChildRelationshipFilterFeatureListIsComplete` failure. VM 1 returned identical summary files and the same multiset of 12,529 terminal records. Their order differed, and verified wall increased 0.51%. CLI 1 and VM 2 wall differences were also below 5%. One pair per shard provides no whole-gate significance estimate.

The sum of the five wrapper walls was 8,407.358 s from source and 7,948.054 s with verified binaries. Adding both producers brings the verified subtotal to 7,983.200 s. The apparent 424.157 s (5.05%) difference combines unequal verdicts and timeout-censored runs. The standalone history validators also rejected both sets of receipts for both packages. Neither route completed a passing full local gate. The ordinary gate keeps its existing executable path.

## Verification

`gofmt -l` found no unformatted tracked Go files. `go build -p 2 ./...` and `go vet -p 2 ./scripts ./internal/gladecli ./internal/vm` passed. Both local mapping and shard-count checks and all 51 Python local-runner tests passed. `go test -p 2 -count=1 ./scripts -run '^TestCISharedBinary'` passed normally and with `-race`, including the existing execution, corruption, revision, race-mode and wiring checks. A separate `go test -p 2 -count=1 -timeout=0 -json -run NativeConformance ./internal/gladecli ./internal/vm` passed all 75 CLI and 95 VM top-level tests. The base and report-tree runs of `go test -p 2 ./internal/repoguard -count=1` failed the same two tests, `TestPublicCampaignData` and `TestPublicReleaseData`, with seven byte-identical diagnostic lines in order. The pre-review check failed only at repoguard. Its pattern scan passed and it reported the absent private denylist. This measurement commit adds two reports.

The companion report records an independent run at the same base. [Additional measurements and counterexamples](FOLLOWUP-2-5.md)

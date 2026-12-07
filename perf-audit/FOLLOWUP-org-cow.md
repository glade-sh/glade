# Rank 10 follow-up · Org copy at class setup

The setup-only copy-on-write prototype was discarded. A queueable job and an approval work item both wrote through a shared record map into the source org and a sibling class. The 1,000-class setup CLI also missed the 5% wall-time gate.

## Measurements

Base `9d77076758377cf45f1b860faf714e849daa2991`, Go 1.27.4, CGO enabled, Linux/amd64, one Go worker for timings. The build overlay changed the setup branch of `cloneRuntimeOrgForClass` to use `ObjectState.CloneRuntimeSnapshot` for every table in the existing Apex test clone loop. This preserves the private object directory, ID sequences, transaction frames and metadata handling. It shares record and index maps until a writer calls `EnsureMutableObjectRecords`. Method and journal worker clones used the original path.

Each time is a benchstat median from ten samples per build. The focused setup benchmark used the exact `BenchmarkTestOrgClone` body with phase `setup`. The original benchmark used phase `test`. Focused runs alternated binary order with a 200 ms target. The suite benchmark used one complete run per sample.

| Workload | Base → prototype time | Time p | Allocated per run | Allocations per run |
|---|---:|---:|---:|---:|
| Setup clone, empty Account | 402.4 → 270.2 µs | <0.001 | 231.3 → 191.4 KiB | 1,218 → 418 |
| Setup clone, populated Account | 413.4 → 283.5 µs | 0.004 | 232.9 → 191.4 KiB | 1,222 → 418 |
| Method clone control, empty | 481.1 → 431.5 µs | 0.529 | 231.3 → 231.3 KiB | 1,218 → 1,218 |
| Method clone control, populated | 413.5 → 379.1 µs | 0.579 | 232.9 → 232.9 KiB | 1,222 → 1,222 |
| Go suite, arithmetic | 0.929 → 0.897 s | 0.912 | 131.8 → 132.2 MiB | 974.2k → 974.2k |
| Go suite, arithmetic with setup | 2.904 → 2.218 s | <0.001 | 544.6 → 498.7 MiB | 3.482M → 2.419M |
| Cold CLI, arithmetic | 1.981 → 2.036 s | 0.579 | 401.8 → 401.8 MiB | 2.940M → 2.940M |
| Cold CLI, arithmetic with setup | 4.279 → 4.257 s | 0.631 | 816.7 → 770.8 MiB | 5.586M → 4.523M |

The CLI used the two 1,000-class fixtures specified in TESTSPEED experiment 10, fixed project paths, cold caches, coverage, JSON, phase counters and an empty duration history. Each pair ran in fresh processes with alternating order. CLI allocations are process totals from separate `runtime.ReadMemStats` runs (median of three). The in-process setup benchmark improved by 23.60%. The end-to-end median improved by 0.52%.

Separate CPU and allocation profiles of the setup CLI attributed 0.77 of 4.26 sampled CPU seconds and 306.76 MiB to `cloneRuntimeOrgForClass` on the base, versus 0.47 of 4.05 seconds and 251.20 MiB on the prototype. Neither arithmetic control had a clone sample. In the baseline Go suite profile, 263.85 MiB of 310.87 MiB on the clone path came from the clone loop itself, predominantly storing object states in the private directory.

A separate entry/exit census observed the same pattern in all 1,000 base setups. Each started with 537 objects, 537 record maps (22 populated and 24 already shared) and 537 already-shared empty index maps. Each setup changed Account rows, replaced its index map and replaced the ID sequence map with an updated Account counter. Object inventory stayed constant. No other record or index content changes were observed. The census detects map replacement, row write versions and net content changes. These fixtures offer no additional populated index maps to share.

## Equivalence

Temporary overlay tests used the same fixture and assertions against both builds.

- `TestPerf5SetupCloneEquivalence` passed in serial execution and with two workers synchronized at method start. All three methods checked static reset, sorted setup rows and IDs, update/delete/insert rollback and governor readings. One method deliberately failed. Both builds produced the same diagnostic, coverage, debug messages and ordered trace events (63, 63 and 64 events, excluding elapsed span durations). Complete raw captures differed. Regenerating profiles with equal span durations also left differently ordered tied entries, including on a repeat of the base.
- `TestPerf5SetupCloneQueueableFirstWrite` used an initialized, empty `AsyncApexJob` table, two setup clones, a compiled Apex `System.enqueueJob` call and `DrainTestSetupAsync`. The base kept the row private. The prototype exposed it to the source and sibling. `recordAsyncJob` writes with `PutRecord` without detaching the table.
- `TestPerf5SetupCloneApprovalFirstWrite` reproduced the `approvalStoreRecord` sequence on an initialized, empty `ProcessInstanceWorkitem` table. It passed on the base and failed on the prototype. A guard inside `PutRecord` alone would also be too late for writers that edit a retrieved record’s nested fields before storing it, including `recordAsyncJobTotals`.

All 40 timed CLI processes passed 1,000 methods. Exit status and raw stderr matched across all 20 pairs. Raw stdout differed across all 20. Removing only the audit’s checked numeric `durationMs` properties produced byte-identical ordered reports, including coverage, in every pair.

## Verification

Only this Markdown report is included in the branch. `gofmt -l` listed neither of the investigated source files. `go build -p 2 ./...` and `go vet -p 2 ./internal/apextest ./internal/storage` passed.

Seven selected Apex runner tests and five storage tests passed both ordinary and race runs (`-p 2 -count=1`, `-timeout=0` for the runner). They include method isolation, class-journal rollback, concurrent worker reuse, empty-index isolation and eight native conformance tests covering approval setup, frozen orgs, schema and static isolation, spread, knowledge, messaging and relationship order. These were focused runtime checks on the retained implementation.

The unfiltered `go test -p 2 ./internal/repoguard -count=1` failed on both the pinned base and the report tree. `TestPublicCampaignData` and `TestPublicReleaseData` produced the same seven redacted findings.

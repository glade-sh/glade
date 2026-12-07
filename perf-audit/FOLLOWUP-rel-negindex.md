# TESTSPEED rank 9 · Empty-feature Developer relationship misses

Dropped the candidate because it changed an Apex child type. On base `9d77076758377cf45f1b860faf714e849daa2991` (Go 1.27.4, CGO), a build overlay enabled the existing negative index for a shaped, namespace-free org with exactly the Developer edition and plain-object markers, optionally with the plain-describe marker.

## Counterexample

Run this test in a Developer project with `"features": []`. Both omitting `settings` (Workload A) and specifying `"settings": {}` reproduced the failure.

```apex
@IsTest
private class RelationshipReadTest {
    @IsTest static void aliasAfterMiss() {
        User before = new User(LastName = 'Probe');
        System.assertEquals('Probe', before.LastName);
        User row = (User) JSON.deserialize(
            '{"Calendars":{"totalSize":1,"done":true,"records":[{}]}}', User.class);
        List<SObject> children = row.getSObjects('Calendars');
        System.debug(children[0].getSObjectType());
        System.assertEquals('CalendarView', String.valueOf(children[0].getSObjectType()));
    }
}
```

Reading `LastName` also checks for a child relationship. On the base that miss completes the spread. On the candidate the miss leaves a partial parent index in the VM. `Calendar` is already installed and supplies the alias `calendars`. The completed index also sees `CalendarView`, which wins the VM's existing tie-break. The later JSON lookup returns the cached hit before checking whether the parent index is partial. The assertion passes on the base and fails on the candidate with `Expected: CalendarView, Actual: Calendar`. The debug message changes too. The negative index proves absence for the first read. It has no information about the winning child type for the second read.

## Equivalence checks

The scratch test `TestEmptyDeveloperRelationshipEdges` enumerated every parent alias and candidate key in an eager org and a completed source-backed org. Every entry was present.

| Empty-feature Developer shape | Eager pairs / keys | Completed source-backed pairs / keys |
|---|---:|---:|
| Settings omitted | 58,322 / 1,655 | 21,802 / 1,038 |
| Empty settings | 58,300 / 1,653 | 58,300 / 1,653 |

`TestEmptyDeveloperDescribeAfterRelationshipMiss` byte-compared global describe, Contact fields and ordered Contact child relationships in the same VM against full materialization. It passed for both shapes. The existing `TestChildRelationshipFilterFallsBackWhenUnsound` passed, including mixed features, namespace, plain phase and stale data.

Workload A had 23 passes and 26 existing compile exclusions. For the suite and `A-C002.M001`, all ten pairs matched on raw stderr, exit status and all report bytes except elapsed times. The selected method also passed after appending global, field and ordered child describes. Its extended report and 20,343 debug bytes matched. Both original and extended traces matched after normalizing host span durations (33 and 185 events, including all 16 governor counters).

## Measurements

`BenchmarkEmptyDeveloperRelationshipMiss` starts each iteration with a fresh shaped VM, excludes setup from its timer, and looks up `Account.NoSuchChild__r`. Ten alternating fresh-process pairs, three iterations per process, GOMAXPROCS=1, benchstat revision `4febdb082b2c`.

| Per miss | Base | Candidate |
|---|---:|---:|
| Wall | 325.08 ms | 6.72 ms |
| Allocated bytes | 35,307,737 | 708,064 |
| Allocations | 322,226 | 7,924 |

Focused wall time fell 97.93%, bytes fell 97.99%, and allocations fell 97.54% (each p < 0.001). Separate CLI CPU profiles attributed 430 ms to `MaterializeStandardObjectSpread` in A-C002.M001 and 590 ms in the full A suite on the base. The candidate recorded zero samples there in both runs.

Cold CLI runs used coverage, an empty duration history and GOMAXPROCS=4. Workload A wall times are medians of ten alternating pairs after a warm-up. B–D each ran once per binary. Bytes and allocations cover one complete CLI `run()` per binary and selection.

| Workload | Wall, base → candidate | Wall benchstat | Allocated MB, base → candidate | Allocations, base → candidate |
|---|---:|---|---:|---:|
| A-C002.M001 | 3.484 → 2.834 s | p = 0.075 | 490.9 → 387.1 | 3,341,544 → 2,468,038 |
| A, 49 methods | 3.762 → 3.041 s | p = 0.002 | 513.8 → 397.1 | 3,568,119 → 2,563,430 |
| B, 322 methods | 114.024 → 118.472 s | 1 pair | 6,457.8 → 6,423.0 | 48,370,240 → 48,447,416 |
| C, 484 methods | 8.957 → 8.491 s | 1 pair | 2,264.2 → 2,278.0 | 17,675,354 → 17,707,248 |
| D, 3,999 methods | 206.974 → 200.990 s | 1 pair | 15,044.2 → 15,036.3 | 166,498,836 → 166,403,648 |

A-C002.M001 missed the significance gate. The full A suite cleared the timing gate, but the counterexample rules out shipping that change. B and C matched on all ordered outcome bytes, stderr and exit status. D matched all ordered case results and exit status. Four cases differed in line coverage, totaling 4,857 covered lines on the base and 4,852 on the candidate. Its stderr matched after removing only the six WARN timestamps. D therefore failed the complete outcome comparison in this pair.

## Verification

`gofmt -l` listed no experimental Go files. `go build -p 2 ./...` and `go vet -p 2 ./internal/vm` passed. The report-only diff changes no Go package. Ordinary and `-race` VM runs both used `-p 2 -count=1 -timeout=0` and passed `TestPlainDeveloperAnonymousNativeConformance`, `TestPlainDeveloperSOSLNativeConformance` and `TestChildRelationshipFilterFallsBackWhenUnsound`.

`go test -p 2 ./internal/repoguard -count=1` failed in `TestPublicCampaignData` and `TestPublicReleaseData`. The same command in a clean checkout of the pinned base printed the same seven diagnostic lines, byte for byte. All seven concern pre-existing paths.

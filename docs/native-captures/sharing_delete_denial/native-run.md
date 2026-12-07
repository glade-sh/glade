# Sharing denial on a single-record delete

The inputs are the four saved test methods in each of `SamProbe62`, `SamProbe66`, `SamProbe67` and `SamProbe68` in `internal/apextest/testdata/conformance/sharing_access_modes/project`. Their Apex source and with-sharing companions are identical after substituting the class suffix. Each run pins the test and the class issuing the delete to the indicated source API.

## APIs 50.0 through 58.0

The archived Salesforce results are in commit `5c5dde830e4d1d12ff5f9bb42af1484f826b1e01`, under `grid-retriage-int6/chunks/chunk-NN.jsonl`. The corresponding `oracle-root/manifest-chunk-NN.jsonl` maps each probe to its class and method. Each range below contains nine consecutive API versions in ascending order. All 144 native outcomes report a failed test with type `System.AssertException`. The test deliberately throws the assertion to return the caught DML exception and its fields. The four class copies agree for each method and API, so `sharing_access_modes/delete_sharing/org.tsv` stores their common message once.

| Class | Method | Chunk | Lines |
| --- | --- | --- | --- |
| SamProbe67 | d2_del_W_sys | 00 | 3288–3296 |
| SamProbe66 | d2_del_W_sys | 02 | 2940–2948 |
| SamProbe68 | d2_del_W_sys | 03 | 2594–2602 |
| SamProbe66 | d2_del_W_def | 04 | 2898–2906 |
| SamProbe68 | d2_del_W_def | 04 | 3292–3300 |
| SamProbe67 | d6_07_none_del_W_sys | 05 | 3180–3188 |
| SamProbe62 | d6_07_none_del_W_def | 07 | 2652–2660 |
| SamProbe67 | d2_del_W_def | 08 | 2703–2711 |
| SamProbe68 | d6_07_none_del_W_def | 08 | 3286–3294 |
| SamProbe62 | d6_07_none_del_W_sys | 09 | 2967–2975 |
| SamProbe62 | d2_del_W_def | 10 | 3366–3374 |
| SamProbe67 | d6_07_none_del_W_def | 10 | 2662–2670 |
| SamProbe62 | d2_del_W_sys | 11 | 3266–3274 |
| SamProbe66 | d6_07_none_del_W_def | 11 | 2915–2923 |
| SamProbe66 | d6_07_none_del_W_sys | 11 | 2957–2965 |
| SamProbe68 | d6_07_none_del_W_sys | 11 | 2816–2824 |

## APIs 62.0, 66.0, 67.0 and 68.0

The original `internal/apextest/testdata/conformance/sharing_access_modes/org.tsv` has the original named tests at lines 31–32 and 85–86, 178–179 and 232–233, 325–326 and 379–380, and 472–473 and 526–527 respectively. Its `RUN-FACTS.txt` records the capture on 2026-11-16. The fixture strips the assertion prefix in that table. This replay includes the prefix in its comparison. The default-mode delete on the object without a grant returns an entity-level security exception at 67.0 and 68.0.

## Direct capture at APIs 58.0–61.0 and 63.0–65.0

On 2026-12-02 from 02:00 to 02:01 UTC, a fresh Developer scratch org ran the four denial probes and the without-sharing success control at each of these seven APIs. The fixture used the original objects, permission sets and API 67.0 SamFmt formatter. Each SamProbe class used the setup and selected methods from SamProbe62. Its class references and both sharing companions carried the target version. The Metadata API 68.0 deployment used `sf project deploy start`. Each class ran synchronously through `sf apex run test` with its matching request API.

The four API 58.0 denials reproduced the archived messages exactly. Each of the seven without-sharing system-mode deletes returned `Assertion Failed: RESULT => ok left=1`. The additional API 58.0 method from SamNeighbor58 returned the complete observation at `internal/apextest/testdata/sharing_access_neighbors/expected.tsv:25` after the assertion prefix. All 36 observations came from intentional test assertions. The CLI deleted the scratch org and a Dev Hub query verified zero active scratch orgs for its unique creation request at 02:01 UTC.

## Local fixture replay

`TestSharingDeleteVersionNativeConformance` reproduced the wording difference on `481bd97873` for each probe at each API from 50.0 through 58.0. With the fix, all 304 denial outcomes across APIs 50.0–68.0 and all 28 runs of the without-sharing success control matched the captured status, exception type and complete assertion message. The replay also matched with the formatter at its original API 67.0 for every direct capture.

| Cluster | Probes from the archive table | Differing pairs before the fix | Differing pairs after the fix |
| --- | --- | ---: | ---: |
| U0083 | `SamProbe62.d6_07_none_del_W_sys`, `SamProbe66.d2_del_W_def`, `SamProbe68.d2_del_W_def` | 27 | 0 |
| U0012 | The other 13 probes in the archive table | 117 | 0 |

## Direct capture at all 19 source APIs

On 2026-12-02 UTC, a fresh Developer scratch org ran all five methods at
each API from 50.0 through 68.0. The API 68.0 deployment used the original
objects and permission sets, the setup and selected methods from SamProbe62,
and the delete methods from SamShW62 and SamShWo62. Each probe and its two
sharing companions used the row's source API. SamFmt retained API 67.0.

All 83 previously recorded assertion messages matched exactly. The other 12
without-sharing controls also returned `Assertion Failed: RESULT => ok left=1`.
The Dev Hub showed the scratch org as active before the capture and absent
after deletion. Replaying the five methods in all four original probe classes
on fold25 (`481bd97873`) reproduced 144 differences, all at APIs 50.0–58.0.

## Replay on int6-fold27-trial

Both delete conformance tests passed against the runtime at `52f94eacf4a1f11157ae78ca13367deae4ae75e3`. The 95 native observations in `sharing_access_modes/delete_sharing/org.tsv` agree with the parent `org.tsv` and the independent `delete_versions/org.tsv` capture after accounting for the assertion prefix. The four probe classes also matched all 76 without-sharing success controls.

| Cluster | Probe and version pairs matching Salesforce on fold27 |
| --- | --- |
| U0012 | All 117 originally differing pairs at APIs 50–58 and all 247 pairs at APIs 50–68 matched. |
| U0083 | All 27 originally differing pairs at APIs 50–58 and all 57 pairs at APIs 50–68 matched. |

At APIs 67 and 68, the default-mode delete on `Sam_None__c` raises the captured entity-level security exception. The system-mode delete still raises the row-level DML exception.

## Independent repeats at APIs 50.0–68.0

On 2026-12-02 UTC, a fresh Developer scratch org ran each of the five methods
twice per source API. A Tooling API query confirmed the source versions of
all 19 probe classes, their 38 sharing companions and the API 67.0 formatter.
Both passes reproduced every original observation. The first pass is in
`sharing_access_modes/delete_versions/org.tsv` at lines 97–191 and the
independent repeat at lines 192–286. The Dev Hub confirmed deletion at 20:05 UTC.

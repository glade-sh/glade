# Heap sample evidence

The saved Apex methods in `internal/apextest/testdata/conformance/heap_throw_point/project` retain strings in a list or map, or convert the strings to Blobs and retain the Blob handles. The checkpoint assertions record the starting footprint, five subsequent heap samples, the final sample, the number of retained values, payload length and completion status.

The 95 rows in `internal/apextest/testdata/conformance/heap_throw_point/grid/org.tsv:2–96` reproduce existing Salesforce observations for APIs 50.0 through 68.0. For each API, the following probe IDs identify the native outcome in `advisor/oracle/fold11-heap/u1-heap-baseline/comparison.tsv`. The export looked up its `native_outcome_sha256` in the adjacent `outcomes.jsonl` and verified the hash of the canonical outcome before copying the method and assertion message. The test subtracts the starting footprint from each runtime's samples because this footprint varies between orgs.

| Saved test method | Archived probe |
| --- | --- |
| listSync | remaining-96c676d7a53af1a353e07330 |
| mapSync | remaining-c0baf683bee007d327cbc120 |
| blobSync | remaining-9ea01032d27f35514511df95 |
| listFuture | remaining-ae56374ea96e3f0a00735275 |
| listQueueable | remaining-392a8cca6dbe62e0cba22610 |

The future and queueable observations came from the same Apex sources as the checked-in project. The 38 native payloads also match the original chunk 03 and 06 observations by SHA-256. Future runs started at 395 bytes through API 66.0 and 405 bytes at APIs 67.0 and 68.0. Queueable runs started at 433 and 443 bytes respectively. Each row records its API and org shape. The archive does not identify a common org across versions. The async assertions therefore compare the first sample to the five later checkpoints and final sample from that same execution.

The four rows in `internal/apextest/testdata/conformance/heap_string_spans/org.tsv:2–5` reproduce `internal/vm/testdata/hosted_heap_allocations/org.tsv:42–45`. The repeated scratch-org runs at APIs 62.0 and 67.0 measured 19 bytes for a ten-character string and a one-character substring after constructing a PageReference. Both the prefix and the interior substring gave that result in anonymous Apex and saved tests. The capture details are in `internal/vm/testdata/hosted_heap_allocations/native-run.md`.

The 4,096-character source and its 1,024-character prefix have a local regression test for distinct spans with the same starting address. The original API 50.0 through 68.0 probes in `internal/gladecli/testdata/conformance/int6-probes/rv/org.tsv:442–460` failed class compilation before measuring heap. The fresh span measurements below reach the allocation and sample it.

The original size-model change (`0b16a9262f`, corresponding to `c0b984740` here) changed value, collection, record, probe and frame charges. The checkpoint grid verifies list, map and Blob growth. The fresh scalar, record, probe and Queueable controls below isolate the individual charges and the async frame reset. The handled-error observations exercise shared and distinct string payloads at APIs 62.0, 67.0 and 68.0 in `internal/apextest/testdata/conformance/handled_error_heap/org.tsv:2–28`. The later span change (`bfb85ad218`, corresponding to `819b89b60`) corrected long-string identity and preserved incremental pricing between changes to the live long strings. The pricing path has a local differential test against full walks.

The saved `route_helper_constructor_content` method takes its first sample in the caller and its second inside the reporting helper. The native per-execution difference is 506 bytes at APIs 50.0 through 66.0 and 511 bytes at APIs 67.0 and 68.0. The existing `hosted_page_content_routes/org.tsv:14` and `:22` cover 62.0 and 67.0, and `hosted_page_content_routes/grid_heap.tsv:2–7` covers six versions. The twelve additional full assertion messages in `hosted_page_content_routes/frame_grid/org.tsv:2–13` cover the remaining APIs. Each native payload matches the digest for `remaining-6746c783ab9fe09cb15d27c4` in `advisor/oracle/fold11-heap/u1-heap-hosted/comparison.tsv` and the original chunk 00 observation.

## Entry-frame samples

A fresh Developer scratch org ran the saved tests and anonymous programs at each API from 50.0 through 68.0 on 2026-12-02. The scratch org was deleted and its Dev Hub reported Deleted. Paths in the table are relative to `internal/apextest/testdata/conformance/heap_pricing/`. Each fixture's RUN-FACTS.txt identifies the source and execution route.

| Observation | Native evidence |
| --- | --- |
| Replacing initialized Integer locals with consecutive heap readings adds zero bytes. | `org.tsv:6` through `:132` (probeCost), `anonymous/org.tsv:4` through `:94` |
| Aliasing the 4,096-character source adds zero bytes. Its 1,024-character prefix and a separate 1,024-character value each add 1,024 bytes. | `org.tsv:8` through `:134` (spans), `anonymous/org.tsv:6` through `:96` |
| Scalar and List, Set and Map measurements include the empty collection, slot, key and value charges. | `org.tsv:2`, `:7` through `:128`, `:133`; `anonymous/org.tsv:2`, `:5` through `:92`, `:95` |
| The first non-null Long local adds 16 bytes. Clearing it releases 12, and a subsequent Long adds 12. A null declaration adds zero. | `long_storage/org.tsv:2–20` (saved), `:21–39` (anonymous) |
| A warmed two-field Apex instance adds 12 bytes before its values. A fresh Account adds 4. Set and cleared fields retain a slot and the name. Replacing a field changes the value charge. | `org.tsv:5` through `:131` (objectCosts), `anonymous/org.tsv:3` through `:93`, `record_storage/org.tsv:2–39` |
| A Queueable's first sample is identical when Test.stopTest runs in the test method or in a helper. | `org.tsv:3–4` through `:129–130` |

The Queueable tests compare two measurements from the same org and API. All synchronous rows report consecutive differences within one execution. The strict heap cache's incremental and full-walk comparisons remain local implementation tests.

## Review reproduction

The review ran the focused tests and 18 selected hosted heap-allocation rows
on `b509932605d5f767d5183ac9ab0902c294aff141`. It also kept those tests and
fixtures while restoring the eight changed production files from merge base
`9326426a`. Go 1.27.4 ran with CGO enabled.

| Check | Merge-base result | Expected |
| --- | --- | --- |
| `TestPassiveRegistrationProjectClassCapacity` | 516 cached and 73 cold unused slots for 1,788 classes | At most 1% spare in each arm |
| `TestLazyClassNameSearchAllocations` | 258 allocations for 256 names | At most 8 allocations |
| `TestHeapPricingNativeGrid` and `TestAnonymousHeapPricingNativeGrid` | Consecutive probe growth of 4 and 0 bytes | 0 and 0 bytes |
| `TestLongLocalHeapStorageNativeGrid` | First non-null Long added 12 bytes | 16 bytes |
| `TestRecordFieldHeapStorageNativeGrid` | Constructing an Account added 90 bytes and assigning its Name added 150 bytes | 4 and 11 bytes |

The added assertions passed with the production files at the starting tip
and failed with those files restored to the merge base. Both runs used the
same tests and fixture sources.

| Check | Added assertion | Merge-base result |
| --- | --- | --- |
| `TestHeapFrozenStaticRootsDivergentAliases` | Index 64 lazy names and the two Holder aliases on the frozen clone with at most 8 allocations | 68 allocations for both alias variants |
| `TestStrictHeapLongStringPrefixIsDeterministic` | Zero growth between initialized samples in the anonymous entry | 4 bytes of growth |
| `TestHeapStringSpansNativeProjectRoutes` | Zero growth between initialized samples before retaining a 1,024-character prefix, without a PageReference | 4 bytes in all four entry cases |
| `TestHeapCheckpointGrowthNativeGrid` | Zero growth between initialized samples in the saved checkpoint test entry | 4 bytes in all 19 entry cases |
| `TestHandledErrorHeapFlagNativeConformance` | Zero growth between initialized samples in the saved handled-error test entry | 4 bytes in all three entry cases |
| `TestHostedHeapAcrossAPIVersions` | Zero growth between initialized samples before a plain same-class helper reads the heap | 4 bytes in both entry cases |

The original eight linked substring cases, 95 checkpoint rows, 27
handled-error rows, and 29 hosted growth cases passed on all three runtimes.
The checkpoint-to-throw comparison also passed on all three. The new saved
entry assertions replay the `probeCost` overwrite pattern. The original
fixture files remain verbatim.

The fresh-process heap test bounds cached registration at one-third of the
eager measurement and cold registration at 40%. Both bounds passed in all
three runs. `TestPassiveRegistrationProjectClassCapacity` fails on the
merge base by directly bounding unused Class slots on both paths.

All 73 focused VM and Apex tests passed on the fixed runtime, including
all 60 hosted-allocation rows and all 95 checkpoint rows. The fresh-process
measurement reported 5.80 MiB cached and 6.30 MiB cold against an 18.28 MiB
eager control. At API 62.0, the strict entry probe accepts three 24-byte
samples under a 24-byte cap, enforces the first Long at 16 bytes, and
charges 4 bytes for an empty constructed Account. Both anonymous and saved
entries exercise planned statement checks and full walks.

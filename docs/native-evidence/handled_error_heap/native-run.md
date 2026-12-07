# Handled batch error heap flag

Captured on 2026-11-30 in a fresh Developer scratch org with an empty feature list, default settings and synthetic Account records. The three named methods of `HandledErrorReaderTest` each submit a single-scope batch. Its execute method catches an ordinary job exception. The helper samples heap usage immediately before constructing a string list and immediately after populating it. It stores the error message, both samples, the reported heap limit, item count, threshold and flag in one Account. The reader queries that record after `Test.stopTest()`.

The application threshold is the first sample plus the configured headroom. The stored flag is true when the second sample exceeds that threshold. The no-payload and ordinary controls use 8,192 bytes of headroom. The crossing and ordinary controls allocate the same 32 strings and differ only in headroom.

## Native capture

Both Apex classes, the project and each CLI request used the indicated API. At each version, `sf project deploy start --source-dir force-app` succeeded. Then `sf apex run test --class-names HandledErrorReaderTest --synchronous` executed all three methods. Each observation assertion emitted one row read from the stored record. The CLI reported status 100 for these intentional assertions. The scratch org was deleted and its removal from the active scratch org list verified.

| API | Capture time (UTC) | No payload | Crossing (+32 bytes) | Ordinary (+8,192 bytes) |
| --- | --- | --- | --- | --- |
| 62.0 | 14:58:01 | false | true | false |
| 67.0 | 14:58:08 | false | true | false |
| 68.0 | 14:58:14 | false | true | false |

All nine rows carried the message `ordinary` and reported an async heap limit of 25,000,000 bytes. [Native measurements](../../../internal/apextest/testdata/conformance/handled_error_heap/org.tsv) · [Case inputs and named methods](../../../internal/apextest/testdata/conformance/handled_error_heap/cases.tsv)

## Pinned Glade comparison

Built `cmd/glade` from `e15f33b0d4587649bac58b319829bd2ef8fb708f`. For each matching source API, `glade test --project . --no-cache --no-serve --class HandledErrorReaderTest --json` returned the three observation assertions. The error message, limit, item counts, configured headroom and flags matched all nine native rows.

| Runtime | No-payload growth (bytes) | 32-item growth (bytes) | Additional growth over control (bytes) |
| --- | ---: | ---: | ---: |
| Salesforce | 24 | 206 | 182 |
| Pinned Glade | 16 | 198 | 182 |

These measurements describe this fixture. The conformance test compares the stored decision, headroom, direction of growth, item count, reported limit and error. The synthetic did not reproduce the reported ordinary-error flag discrepancy.

## Reproducer with shared string payloads

A list containing 32 references to one 584-character error string crossed the 8,192-byte threshold on Glade base and stayed below it in a fresh Developer scratch org. The handler creates the string before the baseline sample. The distinct-payload control appends the loop index to the string for each entry, allocating 32 strings after the baseline. Both cases use 8,192 bytes of headroom and read back the Account written by the handler.

The named tests execute through `Test.stopTest()` in the batch's async limit window. The anonymous scripts invoke the same execute method synchronously. Their observation assertions roll back the synthetic Account writes. Both routes were captured at APIs 62.0, 67.0 and 68.0 on 2026-11-30. The scratch org was deleted and its alias was absent from the subsequent org list.

| Payload after baseline | Native growth | Native flag, both routes | Glade base flag, both routes |
| --- | ---: | --- | --- |
| 32 references to one string | 152 bytes | false | true |
| 32 distinct strings | 18,894 bytes | true | true |

The original nine-row test passed when overlaid on `b19389e6e`. The expanded test fails on the six shared-payload rows on that base. Glade now accounts for string identity in explicit `Limits.getHeapSize()` samples. The expanded conformance test compares the stored message, heap cap, item count, headroom, direction of growth and flag for all 21 rows.

## Shared payload heap boundary

Captured on 2026-11-30 with a Salesforce scratch org at Apex API 62.0, 67.0,
and 68.0. At each version, deployed the fixture with both class metadata files
set to that version. Ran `sharedPayloadCrossing.apex` through Execute Anonymous
at the same API and `HandledErrorReaderTest.sharedPayloadCrossing` through
the Apex test runner. The test invokes a single batch execute scope through
`Test.stopTest()`.

On both routes and all three versions, the two samples differed by 152 bytes
and the persisted flag was true with 148 bytes of headroom.

The loop initializer was isolated separately on both routes and all three
APIs. With both samples taken after a warmup, a zero-iteration classic
`for (Integer i = 0; i < 0; i++) {}` grew the heap by 20 bytes. Using an
already-live `counter` as the initializer target grew it by 12 bytes. A
loop-local `Integer` initialized to null also grew it by 12 bytes. Three
separate non-null declarations grew it by 36 bytes. A saved-test call to a
helper containing the loop measured 8 bytes after the helper returned, the
same as an otherwise empty interval.

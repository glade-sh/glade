# Permission set inventory on the saved test route

Each row in `comparison.tsv` records one execution of `capture_matrix`. The
two fixtures have source constants of 62.0 and 67.0. For each of the 19 request
APIs the project and all four class metadata versions were set to the request
API. The Apex source was copied unchanged from the fixture’s `source` directory.

The native digest and archive line come from the named chunk under
`archived-grid/chunks` at Git commit
`archived-campaign-capture`. Both methods reached their
deliberate assertion and returned an ISP_END envelope. Every envelope had
149 rows, phase A, route test and the fixture's source constant.

The Glade digest comes from the same named test on
`481bd978734143cf23a5b74ae4d25d65e2d151eb`, run with CGO and the test
cache disabled. The test runner's debug sink independently retained the 149
numbered ISP_ROW strings. Decoding each string, joining the original bytes
with LF and computing SHA-256 reproduced the CLI digest in all 38 runs.
The literal envelope differences were organizationId, userId, profileId and
sha256. The archive retains the native assertion message only.

The existing test-route rows in the original inventory fixture’s `org.tsv` contain the three headers, 139
records and three footers at 62.0 and 67.0. Both datasets have 88 permission
sets, 50 non-profile permission sets and one administrator assignment. All
38 local runs reproduced the query text, row order in these captures,
permission flags, types, counts and completeness markers. A consistent
mapping of setup identifiers preserves the license groups, permission-set
references and assignment. The two variable profile-owned names and labels
use the same profile identifier within each pair. The assignment's display
name comes from the administrator in the respective org.

## Native recapture and matched org state

On December 2, 2026, a fresh Developer scratch org ran both unchanged methods
at each API from 50.0 through 68.0. For each API, the capture deployed the four
classes with `sf project deploy start` and ran each named method with
`sf apex run test --synchronous`. Both commands used the matching request API.
An Apex trace flag retained ERROR-level debug messages. The capture retrieved
the log containing each assertion's exact ISP_END carrier, checked contiguous
row ordinals and verified SHA-256 over the decoded row bytes. The Dev Hub
confirmed deletion of the scratch org after capture.

The fresh org had three additional non-profile permission sets in the force
namespace, AxlServiceC2CPermSet, C2CScsPermSet and IdentityWasmRefAppC2CPermSet.
Each appeared once in the full inventory and once in the non-profile query.
The six additional rows account for the change from 149 to 155. PagesCreator
and PagesViewer also had new display labels without the Beta suffix. Among the
38 profile-owned sets, the fresh org had 31 more labels equal to the name
after its initial X. These differences were present in independent SOQL reads
of the setup records. Each query ordered its own records by Id.

For a matched-state control, a separate SOQL read fetched the exact permission
set fields and the current user's assignment from the scratch org. A temporary
Go test loaded those records into Glade's conformance runner before invoking
the original saved test method at each API. The control retained Glade's
local org, administrator and profile identities and linked the imported
assignment to that administrator. Every run returned 155 rows. The last
column of `org.tsv` preserves the raw digest from this control.

All 155 rows of every native run matched the control after translating the
three context identifiers, the assignment's reference to the same user and
that user's display name, and substituting the observed CPU time and heap
size. Serializing the Glade rows in their original order then reproduced
each of the 40 native digests byte for byte. The comparison preserved setup
record IDs, ordering, license references, permission values, query text,
completeness, counts and the remaining governor counters. Changing one
permission flag invalidated the reconstructed digest.

At APIs 50.0 and 68.0 the same native method ran twice against the same
records. Only CPU time changed between each pair of payloads. Both pairs
produced different native digests. These observations account for the HARNESS
dispositions. The fixture asserts false to return a transaction-specific
checksum of org setup data and resource usage.

[Archived and replayed carriers](../../../internal/apextest/testdata/conformance/permission_set_inventory/saved-test-carriers/comparison.tsv) · [Fresh native captures](../../../internal/apextest/testdata/conformance/permission_set_inventory/saved-test-carriers/org.tsv) · [Original native query rows](../../../internal/apextest/testdata/conformance/permission_set_inventory/org.tsv)

## Gate 3 inventory replay

The cluster entries in `g3fix-078.tsv` remain open. Their HARNESS status records the transaction-dependent assertion. The native repeat controls at APIs 50.0 and 68.0 changed digest when only CPU time changed. ID_NORMALIZATION accounts for the differing envelope identifiers. It cannot account for both native outcomes with the same identifiers. Both methods reached their deliberate assertion without a deployment failure, scratch Flow quota failure or approval failure.

The replay used the CLI built from `52f94eacf4a1f11157ae78ca13367deae4ae75e3` and all four unchanged inventory classes. Each project and class metadata file used the Apex API in the ledger. The CLI ran each class's `capture_matrix` method with `--no-cache --no-serve` and the default REST context. For each cited comparison row, the replay verified the archive probe key, API, method, status, exception type and native digest. The Glade digest matched the recorded Glade digest byte for byte. Both carriers contained 149 rows and differed at `organizationId`, `profileId`, `userId` and `sha256`.

Within each fixture, all 19 archived Salesforce envelopes had identical values for every field except `sha256`. Each fixture produced 14 distinct native digests. The same-API repeats isolate CPU time among the recorded measurements. At API 50.0 the 67.0-source fixture used 102 ms and 83 ms. At API 68.0 the 62.0-source fixture used 74 ms and 84 ms. Each repeat changed the native digest while its matched-state Glade digest stayed constant. [Native repeat captures](../../../internal/apextest/testdata/conformance/permission_set_inventory/saved-test-carriers/org.tsv)

At commits `49db0f4fcadf56aa9c6b71eb82dd8e17bfd08c44` and `9c4741b89f11ab32ec404e97d7611a70c3adcd73`, both saved test methods ran at every API from 50.0 through 68.0. All 38 Glade digests matched the replay column in `comparison.tsv`, and all 38 assertions in the original native chunks matched its archived digest column. Both assertions reported 149 payload rows in every comparison. The same four envelope fields differed in all 38 pairs. This includes all 14 pairs in the batch ledger.

The archive manifests at `5c5dde830e4d1d12ff5f9bb42af1484f826b1e01` identify the two methods used in the batch ledger. Line numbers below refer to the manifests under `grid-retriage-int6/oracle-root/` and the native assertions under `grid-retriage-int6/chunks/`. Each assertion range covers APIs 50.0 through 68.0 in order.

| Probe | Saved method | Manifest entry | Native assertions |
| --- | --- | --- | --- |
| `loose-1021c0f8def7c627fc6c5a78` | `IspInventoryTest62.capture_matrix` | `manifest-chunk-11.jsonl:56` | `chunk-11.jsonl:838–856` |
| `loose-4cb57a104818def4749c7df4` | `IspInventoryTest67.capture_matrix` | `manifest-chunk-10.jsonl:81` | `chunk-10.jsonl:1309–1327` |

The 14 batch pairs produced ten distinct pairs of raw assertion messages. Within each of U0358, U0360, U0362 and U0364, both APIs returned the same native message and the same Glade message. Each of the six remaining clusters covers one API. [Batch ledger](../../../internal/apextest/testdata/conformance/g3fix_ledger/g3fix-078.tsv)

Both saved methods select the current user's permission-set assignment. For each source version, the supplemental assignment's `AssigneeId` differed from the `userId` in all 19 corresponding archived assertions. Substituting that row would hash a different administrator's assignment. [API 62.0 assignment](../../../internal/apextest/testdata/conformance/permission_set_inventory/org.tsv#L290) · [API 67.0 assignment](../../../internal/apextest/testdata/conformance/permission_set_inventory/org.tsv#L580)

The archived assertions omit the individual payload rows. The repeat controls establish that CPU time can change the digest. The CPU and heap values for each of the 14 original transactions remain unknown.

At `7833cad40112af1b2cf04c2290571d655b2aa705`, all 38 Glade replays returned the same assertion message in the CLI's test result and in its full run report. All 38 archived Salesforce messages were 350 characters long and decoded to complete JSON. Comparing the decoded messages reproduced the four differing fields for both fixtures at every API from 50.0 through 68.0. The CLI preserved the end of the assertion in every case.

Grouping the 40 fresh Salesforce captures by fixture, CPU milliseconds and heap bytes gives 31 groups and 31 distinct native digests. Every repeated group has one digest. For example, `IspInventoryTest62` used 75 ms and 60,724 bytes at APIs 54.0, 56.0 and 60.0 and returned the same digest each time. At APIs 61.0 and 67.0 the same fixture used 87 ms, recorded 60,724 and 60,729 heap bytes respectively, and returned two different digests. These controls explain why matching a CPU value alone cannot identify the original transaction. [Native measurements and verified digests](../../../internal/apextest/testdata/conformance/permission_set_inventory/saved-test-carriers/org.tsv)

In all 38 comparisons, the first differing byte in the decoded JSON was at offset 11 or 12 (counting from zero), inside the value of `sha256`, the first field. Only the string values for `sha256`, `profileId`, `userId` and `organizationId` contained differing bytes. Both messages used canonical Base64 and had the same JSON field order and value boundaries. The identifier at the end of the decoded message was `organizationId`. [Archived assertion locations and replay digests](../../../internal/apextest/testdata/conformance/permission_set_inventory/saved-test-carriers/comparison.tsv)

Counting from zero in the full 350-byte assertion message, the first difference was at offset 40 in four of the 14 assigned pairs and at offset 41 in the other ten. The last difference was at offset 345 in every assigned pair. To check the encoding, the replay replaced the four differing quoted values in the original Glade JSON with their archived native values and Base64-encoded those bytes. This reproduced the full native assertion byte for byte in all 38 comparisons across APIs 50.0 through 68.0.

Both methods also ran with `--runtime-rest-api-version` set explicitly at each REST version supported by this build (60.0, 65.0, 66.0, 67.0 and 68.0). All ten assertion messages matched the corresponding default-REST replay byte for byte.

## Glade checksum inputs

At `e60f12eb6e03eecfab75187eb08be4f05a1b3a9e`, the saved-test debug sink returned 149 consecutively numbered `ISP_ROW` records for each of the 38 fixture and API pairs. SHA-256 over the decoded bytes joined with LF reproduced the digest from the unmodified CLI in every case. Appending a trailing LF changed every digest.

For each fixture, rows 0 through 147 were byte-identical at every API. Row 148 recorded 4 ms of CPU time in every run. Its only varying field was `heapBytes`. Replacing that one integer in the API 50.0 payload reproduced the complete local payload byte for byte at all 19 APIs.

| Request API | Glade heap bytes in row 148 |
| --- | ---: |
| 50.0–61.0 and 63.0–66.0 | 57,743 |
| 62.0 | 57,896 |
| 67.0 | 57,906 |
| 68.0 | 57,753 |

Of the 14 assigned pairs, only U0419 used a different local heap reading from API 50.0. The original native assertions retain the checksum but omit row 148. The later native repeats at APIs 50.0 and 68.0 show that the digest can change even with the same identifiers, records and heap reading. [Archived checksums](../../../internal/apextest/testdata/conformance/permission_set_inventory/saved-test-carriers/comparison.tsv) · [Native repeat measurements](../../../internal/apextest/testdata/conformance/permission_set_inventory/saved-test-carriers/org.tsv)

## Permission set inventory on the saved-test route

On 2026-12-02 both capture_matrix methods ran in a fresh Developer scratch org at every class and request API from 50.0 through 68.0. The four classes from internal/apextest/testdata/conformance/permission_set_inventory/source were deployed as version-suffixed copies. The 62.0 and 67.0 constants inside the two helpers identify the fixture. Tooling ApexClass.ApiVersion confirmed the compilation version of every test class.

Each test deliberately failed. The assertion carried a SHA-256 digest of the ordered JSON strings emitted by its own execution. For each test we located the matching ISP_END marker in its debug log, decoded the native log's escaped pipes, verified successive ISP_ROW indexes from 0 through 148, and hashed the decoded row bytes joined with LF. Every digest in the inventory-test/org.tsv table matched its assertion. The capture and replay tables are in internal/apextest/testdata/conformance/permission_set_inventory/inventory-test. The table also records counts from the three query headers, the name/label relationship from every profile-owned query row, and the counters from the final row. The captured actor and setup-record identities stay private. Both scratch orgs created during capture setup and execution were deleted and their absence verified in the Dev Hub.

All 38 profile-owned permission sets had a Name consisting of X followed by the exact Label. For 31 sets the earlier fixture supplied a stable Name and a different, ID-shaped Label. Those 31 Names matched this capture literally. Two other sets used the current profile ID as their Label and five used text labels. All 50 non-profile sets retained their individual names and labels. The existing org.tsv in the parent directory preserves the earlier observations.

The repeat of IspInventoryTest62 at API 66.0 changed only the CPU sample across all 149 rows. It produced a different digest. CPU and absolute heap samples are included in the digest and recorded here in full.

## Heap control

At source APIs 50, 66, 67 and 68 a versioned copy of IspInventoryTest62 had two methods. The first ran the original test. The second kept its context, administrator query, runAs block and finishCapture call, and omitted the call to capture inside runAs. Both methods emitted verified digests. The original fixture uses one test method per class. The full control reported 15 more native heap bytes than the corresponding single-method fixture.

| API | Native full bytes | Native empty bytes | Glade full bytes | Glade empty bytes |
| --- | ---: | ---: | ---: | ---: |
| 50.0 | 59226 | 2123 | 57735 | 630 |
| 66.0 | 59226 | 2123 | 57735 | 630 |
| 67.0 | 59231 | 2128 | 57898 | 793 |
| 68.0 | 59231 | 2128 | 57745 | 640 |

Inventory collection added 57,103 bytes on Salesforce and 57,105 bytes on Glade. The serialized inventory included two additional bytes in the local actor's display name. Removing serialized payload growth on each side leaves 588 bytes on both sides for the 147 additional list elements. Glade's heap model measures reachable values above a local baseline. Its CPU counter estimates executed work. The full and empty controls retain the absolute readings on both sides.

## Local replay

Stage the two original fixture classes for each entry point in a temporary DX project. Set both class metadata versions and the project version to the API being tested. In `glade.yml`, set `profilePermissionSetLabels: name-suffix` under `org:` to replay this inventory. Run the named capture_matrix method and collect its System.debug output. Verify the ordered rows and the assertion digest by the same procedure used on Salesforce.

Compare every row in its original order, including JSON member order, query text, counts, nulls, and permission flags. Bind each record identity in both directions, checking its three-character prefix and 18-character checksum at every occurrence. For the two current-profile-derived set names, check both the label against ProfileId and the name against the label. Check Assignee.Name and AssigneeId against the test actor's queried User record. Retain CPU and absolute heap readings as separate numerical observations. The paired control above checks inventory heap growth.

In replay.tsv, native_row identifies the line in org.tsv. archived_native_line refers to grid-retriage-int6/chunks/chunk-11.jsonl for fixture 62 and chunk-10.jsonl for fixture 67 at commit 5c5dde830e4d1d12ff5f9bb42af1484f826b1e01. Those original assertions carry a terminal digest. The fresh capture supplies the digest-linked debug rows. Each compared_rows_sha256 covers all 149 ordered JSON rows after assigning identifiers by first binding, representing the verified actor display name by its role, and representing the two resource measurements by their field names. glade_payload_sha256 covers the original Glade bytes.

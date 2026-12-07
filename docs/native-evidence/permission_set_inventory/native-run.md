# Permission set inventory on the saved test route

Each row in `comparison.tsv` records one execution of `capture_matrix`. The
two fixtures have source constants of 62.0 and 67.0. For each of the 19 request
APIs the project and all four class metadata versions were set to the request
API. The Apex source was copied unchanged from the fixture’s `source` directory.

The native digest and archive line come from the named chunk under
`grid-retriage-int6/chunks` at Git commit
`5c5dde830e4d1d12ff5f9bb42af1484f826b1e01`. Both methods reached their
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

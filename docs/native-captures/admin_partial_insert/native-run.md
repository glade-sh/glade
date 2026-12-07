# Administrator partial Account insert after permission set assignment

The native ledger records one named Apex test result per method at each class source API from 50.0 through 68.0. The 76 permission set assignment entries report `fail` and `System.AssertException` from the fixture's deliberate assertion. The observation column preserves its full message, including the readback result. The source project and captured rows are under `internal/apextest/testdata/conformance/standard_custom_field_admin/` in `project/` and `partial_insert/org.tsv`.

The assignment observations come from `ledger/native-c0-import-a13a222a28fd-0001.jsonl` at commit `ea672133b9e83c7ff08af582d1b806ba1c3bec69`. The capture timestamps run from 2026-11-26T07:28:30.628388+00:00 to 2026-11-26T07:44:22.730900+00:00. The probe-to-method mapping comes from the grid manifests at `5c5dde830e4d1d12ff5f9bb42af1484f826b1e01`.

| Named test | Native probe | First ledger line (50.0) | Last ledger line (68.0) |
| --- | --- | ---: | ---: |
| FlsTest62.pA_dbif | methodfixture-17167b3ec04cd040cba78a34 | 249 | 2064 |
| FlsTest62.pB_dbif | methodfixture-b72cd44a0a62015e357cdc05 | 255 | 2070 |
| FlsTest67.pA_dbif | methodfixture-f786a3aa2eddf61d3c40c76a | 2203 | 2671 |
| FlsTest67.pB_dbif | methodfixture-45cc8546d52920b39285afdf | 2209 | 2677 |

On 2026-12-02, a fresh Developer scratch org reproduced all 76 assignment
messages. A single Metadata API 68.0 deployment included the fixture fields
and permission set, with each test class copied at each source API. Each named
test ran in its own transaction as the default administrator.

The last 38 rows in the ledger record the controls from that run.
`FlsTest62.aA_dbif` and `FlsTest62.aB_dbif` omit the permission set
assignment. Both save and read back the field through API 66. At APIs 67
and 68, each reports a field-access error and the readback fails.
The Dev Hub confirmed deletion of the scratch orgs created for the capture.

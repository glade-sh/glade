# Record access identity and row order

On 2026-12-02 the Salesforce native capture ran all three recordAccess methods in [PermMuteOther.cls](../../../../internal/apextest/testdata/conformance/permset_muting_multiple/PermMuteOther.cls) at each class API from 50.0 through 68.0. The Developer scratch deployment included the base permset_muting project, Other.field-meta.xml, MuteGrant.permissionset-meta.xml and mixed.xml from this fixture. The actor queried their own UserRecordAccess for a privately owned custom record and one owned by a different user. Both queried records were returned. The query has no ORDER BY.

[mixed-org.tsv](../../../../internal/apextest/testdata/conformance/permset_muting_multiple/record_access/mixed-org.tsv) preserves each full OBS payload and its array order. Three distinct generated IDs are represented by their roles wherever they occur, including in REST URLs. Each row’s implicit Id and URL identify its RecordId. The actor sees full access on their own record and no access on the other record.

The three methods ran a second time without redeployment at APIs 51.0, 58.0, 66.0 and 67.0. Eight of twelve repeated queries reversed their result order. The scratch owner deleted the org and verified the Deleted status in the Dev Hub.

Glade replayed the same 57 methods and versions before and after the projection fix. On the base branch, all 57 observations contained a distinct synthetic access-row ID. On the release branch, all 114 rows have the target ID in both the row and its URL. Substituting the same three generated ID roles on both sides leaves 27 complete payloads equal and 30 differing only in the order of the two records. The original comparisons and native arrays retain their order.

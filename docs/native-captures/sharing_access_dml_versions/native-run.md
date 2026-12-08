# User-mode DML access checks

A fresh Developer scratch org ran the named Apex tests between 2026-12-02 00:03 UTC and 2026-12-02 00:05 UTC. The deployment used Metadata API 68.0. The DML test class and its with-sharing and without-sharing helpers each used the source API in the row.

The project used the objects, permission sets and API 67.0 SamFmt formatter from the sharing_access_modes fixture. Each versioned SamProbe class contained the setup and selected test methods from SamProbe62, with the numeric suffix on class references set to the source API. Each called SamShW or SamShWo helper retained the original upd and del methods. The f_undelete_obj_stmt_user test retained the std() setup and test body from sharing_access_follow/SamFollow62. The n_ tests used the setup and method bodies from sharing_access_neighbors/SamNeighbor54. The selected methods are listed in cases.tsv.

The Salesforce CLI deployed the project with `sf project deploy start` and ran all 19 test classes with `sf apex run test`. Each method ran in its own test transaction. The observation is the complete text after the fixture's `RESULT => ` assertion marker. SamFmt replaces generated record IDs with `[ID]` before the assertion. The controls exercise a create grant, a user-owned record and an object with no read grant.

The Salesforce CLI deleted the scratch org at 2026-12-02 00:05 UTC. A local org lookup confirmed its removal, and a Dev Hub query returned zero ActiveScratchOrg rows for the created org.

## Partial user-mode undelete

The additional 19 rows in org.tsv replay SamFollow62.f_undelete_obj_partial_user. The test passes a singleton ID list and allOrNone=false. The user can read the custom object and lacks the delete grant. Each native result contained one unsuccessful UndeleteResult with the captured status code and message.

For APIs 50.0–61.0, all four SamFollow variants have native observations in commit `5c5dde830e4d1d12ff5f9bb42af1484f826b1e01`. In `grid-retriage-int6/chunks` the ranges are chunk-00.jsonl lines 2633–2644, chunk-03.jsonl lines 3143–3154, chunk-04.jsonl lines 3213–3224, and chunk-09.jsonl lines 2873–2884. For 62.0, 66.0, 67.0, and 68.0 the original rows are in the sharing_access_follow org.tsv.

On 2026-12-03 UTC a fresh Developer scratch org ran the missing 63.0, 64.0, and 65.0 tests. The deployment used the sharing_access_follow project with copies of SamFollow62 saved under their corresponding class names and source APIs. Salesforce CLI ran each named method synchronously at its source API. Each complete assertion message agreed with the archived rows.

Salesforce CLI deleted the scratch org. Its Dev Hub provisioning record showed Deleted and the matching active scratch org count was zero.

An independent capture on December 3, 2026, between 00:02 and 00:06 UTC returned the same complete assertion at APIs 63.0, 64.0 and 65.0. Each class used the original setup, formatter call and method from SamFollow62. The Dev Hub confirmed deletion of this scratch org and returned zero matching active scratch orgs.

An independent Developer scratch org ran the three supplemental source APIs on 2026-12-02 UTC using Salesforce CLI 2.159.7 and Metadata API 67.0. Tooling API confirmed each deployed class version. All three synchronous tests returned System.AssertException with the same complete assertion messages. After deletion, the Dev Hub showed the provisioning record as Deleted and zero matching active records.

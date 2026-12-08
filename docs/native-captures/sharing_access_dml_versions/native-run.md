# User-mode DML access checks

A fresh Developer scratch org ran the named Apex tests between 2026-12-02 00:03 UTC and 2026-12-02 00:05 UTC. The deployment used Metadata API 68.0. The DML test class and its with-sharing and without-sharing helpers each used the source API in the row.

The project used the objects, permission sets and API 67.0 SamFmt formatter from the sharing_access_modes fixture. Each versioned SamProbe class contained the setup and selected test methods from SamProbe62, with the numeric suffix on class references set to the source API. Each called SamShW or SamShWo helper retained the original upd and del methods. The f_undelete_obj_stmt_user test retained the std() setup and test body from sharing_access_follow/SamFollow62. The n_ tests used the setup and method bodies from sharing_access_neighbors/SamNeighbor54. The selected methods are listed in cases.tsv.

The Salesforce CLI deployed the project with `sf project deploy start` and ran all 19 test classes with `sf apex run test`. Each method ran in its own test transaction. The observation is the complete text after the fixture's `RESULT => ` assertion marker. SamFmt replaces generated record IDs with `[ID]` before the assertion. The controls exercise a create grant, a user-owned record and an object with no read grant.

The Salesforce CLI deleted the scratch org at 2026-12-02 00:05 UTC. A local org lookup confirmed its removal, and a Dev Hub query returned zero ActiveScratchOrg rows for the created org.

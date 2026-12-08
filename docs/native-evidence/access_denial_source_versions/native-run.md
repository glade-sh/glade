# User-mode access denials at Apex source APIs 50.0–68.0

The fixture is in `internal/apextest/testdata/conformance/access_denial_source_versions`. Salesforce ran the original 32 named test methods in `cases.tsv` at each of the 19 source versions. Each row in `org.tsv` contains the exception type and full assertion message returned by the synchronous Apex test API. The fixtures use assertions to report the observed result, including successful writes. The sharing fixtures mask record IDs as `[ID]` inside Apex.

## Capture

A fresh Developer scratch org used the definition from `internal/apextest/testdata/conformance/standard_custom_field_scoped/project/config/project-scratch-def.json`, including the scoped user-mode permission feature. The deployment combined the object and permission-set metadata from the three projects in `cases.tsv`. Files shared by the projects had identical contents.

For each source version, the deployment included separately named copies of the selected methods from `SamGate55`, `SamProbe62` and `Probe62`, with their original setup methods. Each copy called the corresponding version of the with-sharing and without-sharing helpers. The test method bodies and helper bodies came from the fixtures. Only class names and references to those classes changed. The shared formatter retained its original source API 67.0. The deployment used Metadata API 67.0.

Each test ran with `sf apex run test --synchronous` at the request API matching its deployed source API. The test runner gave each method a separate transaction. The capture took place on December 1, 2026 UTC.

## Replay

`TestAccessDenialSourceVersions` applies each captured source version to the entry class and its two sharing helpers where applicable. It compares Glade's exception type and complete named-test result message with the corresponding Salesforce row. The granted-field, owned-record update and system-mode insert methods supply successful controls.

The original fixtures also contain numbered copies of the entry classes. For the scoped methods, setup, and sharing operations exercised here, their implementations agree after renaming the versioned classes. The batch replay varied the executing source API for each numbered copy and compared its result with the native observation at that API. All 3,249 comparisons matched across 171 class and method combinations. This includes 646 successful and failing control comparisons.


The direct-statement recapture used the original neighbor classes at APIs 54.0, 58.0, 61.0 and 67.0. Five assertions in the batch paths had stale local expectations. Their exact Salesforce observations appear in `direct-neighbors.tsv`. The scratch org was deleted after the runs. The Dev Hub reported the unique provisioning record as Deleted and returned zero matching active scratch orgs.

Three additional methods exercise separate access paths. For a create-only grant, `n_create_only_ups_user` saved at APIs 54.0, 58.0, 61.0 and 67.0. A read-only statement insert in `n_readonly_ins_user` raised SecurityException at 54.0 and TypeException at 58.0 with the operation-denied message. At 58.0 the system-mode delete in `n_hidden_del_sys_text` reported insufficient access rights on object id. Those observations differ from the local neighbor baselines for those operations. The ten batch clusters cover read-only upsert, partial CRUD, explicit user-mode record access, field access and static count.

On December 3, 2026 UTC, a fresh Developer scratch org ran `d5_04b_dbins_f_mixed` at source APIs 50.0 through 54.0. Each class used the setup from `SamGate55` and the shared `SamFmt` formatter. The synchronous Apex test request matched the class API. The partial user-mode list insert saved the first and last records and returned a field error on the middle record. A count query found two saved records and none with the denied record’s name. Anonymous Apex rejected `System.runAs(User)` at all five APIs because it requires a test method. The Dev Hub confirmed deletion of the scratch org.

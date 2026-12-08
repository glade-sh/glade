# Native Profile and PermissionSet field inventory

Captured on 2026-11-27 in a fresh Developer scratch org with default
features. The org was deleted after the run.

The same composite probe body was deployed under separate class names at
saved Apex APIs 51.0, 62.0, and 68.0. All three saved test methods passed.
At API 68.0, the method also logged every reflected field name and its
queried value. The same body ran in Execute Anonymous at API 68.0 as a
route control. The two per-field inventories matched. The fixture records
the shared inventory once.
[Apex probe](../../../internal/apextest/testdata/conformance/profile_permission_inventory/VersionProbe4f6d57e5c44d.cls)
[Captured field inventory](../../../internal/vm/testdata/conformance/profile_permission_inventory/org.tsv)

| Object | Fields | True | Null |
| --- | ---: | ---: | --- |
| Profile | 439 | 221 | 0 |
| PermissionSet | 440 | 221 | 1 (`PermissionSetGroupId`) |

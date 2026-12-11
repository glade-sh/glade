Synthetic capture, 2026-11-23. One fresh 1-day Developer scratch org per run. One anonymous run read every Permissions field of the running System Administrator Profile and of its profile-owned PermissionSet and listed the fields that were true, at APIs 62.0 and 67.0. The 62.0 list is a subset of the 67.0 list. No field read as null on the Profile; the permission set had one null, PermissionSetGroupId. The org was deleted and verified gone.

## NEIGHBOR PROBES

- **NEEDS-CAPTURE** At API 68.0 the anonymous and saved captures in `subscriber-query/org.tsv` and `inventory.json` (`b35451951`, 2026-11-25) omit `PermissionsAllowDirectAgenticWriteMode` (439 Profile and 440 PermissionSet fields). Both anonymous runs on 2026-12-07 found it false on both objects (440/441). Removing it reproduces both historical anonymous maps.
  A fresh one-day Developer scratch with no extra features ran `subscriber-query/inventory.apex` and `tier2/inventory/GladePermissionInventory.cls` twice per API as System Administrator. Tooling verified the deployed source APIs. Deletion was verified. The saved field and enabled-value hashes and null counts match the fresh anonymous results.
  Both API 67.0 repeats omitted the field. Both inventory fixtures already cover anonymous and saved API 50.0. Reproduce the API 68.0 omission on both routes and record both full inventories with the setting or rollout that distinguishes them before selecting a schema.
  The four API 68.0 observations use SHA-256 of comma-joined names in Apex sort order. Both anonymous runs returned 221 enabled on each object, zero Profile nulls and one PermissionSet null. The enabled-value hashes are `a5f8260a2a3b7b9b5e134a44a49089ed93edb84e240228add66cc400e56894e4` for Profile and `994d89deff4a7fad1d661bcdcb2ff5818d2917b216f5566e49f615f0c5a684a7` for PermissionSet.

  | Route | Repeat | Profile fields | PermissionSet fields |
  | --- | --- | --- | --- |
  | Anonymous | 1 | `9fa2551f144648ce2d2cafa93228c0d0b39e5a1c4ff05be4568378f59ae63002` | `a62550215d3fb793281a9fa92f267429f1bc6218a768c5d3af0bae51152e542c` |
  | Anonymous | 2 | `9fa2551f144648ce2d2cafa93228c0d0b39e5a1c4ff05be4568378f59ae63002` | `a62550215d3fb793281a9fa92f267429f1bc6218a768c5d3af0bae51152e542c` |
  | Saved | 1 | `9fa2551f144648ce2d2cafa93228c0d0b39e5a1c4ff05be4568378f59ae63002` | `a62550215d3fb793281a9fa92f267429f1bc6218a768c5d3af0bae51152e542c` |
  | Saved | 2 | `9fa2551f144648ce2d2cafa93228c0d0b39e5a1c4ff05be4568378f59ae63002` | `a62550215d3fb793281a9fa92f267429f1bc6218a768c5d3af0bae51152e542c` |

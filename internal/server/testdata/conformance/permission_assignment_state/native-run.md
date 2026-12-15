# Direct permission set assignment state

Captured on 2026-12-09 in a fresh Developer scratch org. The complete matrix covers APIs 51.0 through 68.0. Each row uses the API version in its first column for both the request and, for executeAnonymous, the Apex source. The setup created an empty permission set named `DirectAssignmentStateProbe`. The REST writes targeted an assignment of that set to the running user.

The describe rows record the presence of `IsActive` and its type, createable, updateable, nillable, defaultedOnCreate, and defaultValue facets, in that order. The profile queries select either `Id` or `IsActive` from the running user's profile-owned assignment through REST and Tooling. Record IDs are represented by `present`. The anonymous requests ran the adjacent Apex sources and read their assertion messages. At 52.0 and 68.0, a separate control created and assigned its own empty permission set, queried the read-only field, updated the expiration date on that queried record, and observed the resulting active state.

The REST insert control supplied only `AssigneeId` and `PermissionSetId`, then queried the new row by ID. The write probes supplied an explicit JSON false, true, or null for `IsActive` on POST and PATCH. The HTTP column records the response status. Failed requests record the Salesforce error code. At API 51.0 an explicit write returned `No such column 'IsActive' on sobject of type PermissionSetAssignment` with no fields member. At API 52.0 it returned `Unable to create/update fields: IsActive. Please check the security settings of this field and verify that it is read/write for your profile or permission set.` with `IsActive` as the only field. At 51.0 a Tooling query for Id returned `sObject type 'PermissionSetAssignment' is not supported.`

The P0 REST describes at APIs 62.0 and 67.0 also record the label `Is Active` and an empty reference list. Its API 67.0 Tooling EntityParticle capture records false for both `IsComponent` and `IsPermissionable`. [P0 captures](../../../../apextest/testdata/conformance/standard_describe_profiles/P0)

Successful temporary assignments were deleted between versions. Scratch org deletion was verified on the Dev Hub.

## NEIGHBOR PROBES

NEEDS-CAPTURE — API 50.0, direct assignment with omitted or explicit `IsActive`, profile and inserted value reads, and REST and Tooling field visibility. The scratch-org retry reached the cleanup of a successful REST insert. The CLI rejected the bodyless DELETE before the collector saved the version's response table. The API 50 saved-test observation for dynamic `put('IsActive', false)` remains in `internal/apextest/testdata/conformance/g2p_application_menu/org.tsv`.

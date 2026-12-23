# Standard fields absent from the plain Developer shape

Capture paths are relative to `internal/apextest/testdata/conformance/`.

## Rule

A standard field does not exist when all of these hold:

1. The storage field policy lists it under `plain_developer_absent` in
   `internal/storage/standard_field_surfaces.json`. That list is now
   `UserRole.PortalRole`, `User.PortalRole`, `User.IsPortalEnabled`,
   `PermissionsViewProductLimits` on `PermissionSet`,
   `Profile`, `MutingPermissionSet` and `UserPermissionAccess`, and
   `PermissionSetLicense.MaximumPermissionsViewProductLimits`.
2. The project declares the plain Developer scratch definition: edition
   Developer, no features and no settings (`project.PlainDeveloperObjectShape`).
3. The source API is 50.0 through 68.0.
4. The project does not declare the field in its own object metadata.

When the rule holds, every route agrees:

- A static query that selects the field, filters on it, or reaches it
  through a parent path (`User.UserRole.PortalRole`) fails to compile with
  `No such column '<Field>' on entity '<Object>'`. The anonymous route prints
  the native excerpt and caret: the bracket column for a direct field, the
  path start for a parent path.
- Dot access on a typed record fails to compile with
  `Variable does not exist: <Field>`.
- A saved class with either form fails to deploy with the same messages.
- `Database.query` throws `System.QueryException` (No such column).
- `SObject.get` throws `System.SObjectException` (`Invalid field <Field> for <Object>`).
- Describe does not list the field.

Fields next to it stay: `UserRole.PortalType`, `PortalAccountId` and
`PortalAccountOwnerId` compile and query.

- NATIVE userrole-describe userrole_portal_fields_plain_developer/org.tsv:2 anonymous 50.0
- NATIVE userrole-describe userrole_portal_fields_plain_developer/org.tsv:19 anonymous 67.0
- NATIVE userrole-static-select userrole_portal_fields_plain_developer/org.tsv:21 anonymous 50.0
- NATIVE userrole-static-select userrole_portal_fields_plain_developer/org.tsv:37 anonymous 66.0
- NATIVE userrole-static-select userrole_portal_fields_plain_developer/org.tsv:38 anonymous 67.0
- NATIVE userrole-static-select userrole_portal_fields_plain_developer/org.tsv:39 anonymous 68.0
- NATIVE userrole-portal-type-control userrole_portal_fields_plain_developer/org.tsv:57 anonymous 67.0
- NATIVE userrole-where userrole_portal_fields_plain_developer/org.tsv:76 anonymous 67.0
- NATIVE userrole-parent-path userrole_portal_fields_plain_developer/org.tsv:95 anonymous 67.0
- NATIVE userrole-dot userrole_portal_fields_plain_developer/org.tsv:114 anonymous 67.0
- NATIVE userrole-dynamic userrole_portal_fields_plain_developer/org.tsv:133 anonymous 67.0
- NATIVE userrole-get userrole_portal_fields_plain_developer/org.tsv:171 anonymous 67.0
- NATIVE userrole-istest userrole_portal_fields_plain_developer/org.tsv:190 istest 67.0
- NATIVE userrole-deploy g3fix_ledger/deployment_companions/diagnostics.jsonl:9 deploy 50.0-68.0
- NATIVE permission-static plain_developer_absent_permission_fields/org.tsv:2 anonymous 50.0
- NATIVE permission-static plain_developer_absent_permission_fields/org.tsv:19 anonymous 67.0
- NATIVE permission-static plain_developer_absent_permission_fields/org.tsv:39 anonymous 68.0
- NATIVE permission-dot plain_developer_absent_permission_fields/org.tsv:114 anonymous 67.0
- NATIVE permission-describe plain_developer_absent_permission_fields/org.tsv:133 anonymous 67.0

## Implementation

- `storage.StandardFieldAbsentFromDeveloperShape` reads the policy
  list and the declared shape. Storage already removed these fields from the
  shaped definition, so the run-time routes matched native before this
  change.
- `internal/sema` asks the same predicate in the SOQL field check
  (`featureFieldUnavailable`, the parent-path leaf in `checkQueryField`) and
  in dot access (`semaUnavailablePolicyField`).

Tests: `TestUserRolePortalFieldsNativeConformance`,
`TestPlainDeveloperAbsentPermissionFieldsNativeConformance`,
`TestUserRolePortalFieldsClassDeployRoute` and
`TestUserRolePortalFieldsMergeBaseBoundaries` (`internal/apextest`).

## Merge-base behavior with no native row

- No scratch definition (unspecified shape): the fields resolve.
- A declared shape without its own capture, such as `Communities` with a
  setting that no row has: the portal fields resolve, as in v0.4.3.

## Portal fields in other Developer shapes

`User.IsPortalEnabled`, `User.PortalRole` and `UserRole.PortalRole` are also
absent in the captured definitions that do not enable networks, and only in
exactly those (`portalFieldsAbsentDefinitions` in
`internal/project/standard_field_shape.go`). `Communities` alone is one of them:
the license does not add the fields, the `enableNetworksEnabled` setting does.

- NATIVE portal-by-shape developer_portal_fields_by_shape/org.tsv anonymous 50.0-68.0
- NATIVE user-portal-deploy user_portal_fields_plain_developer/deploy.tsv deploy 50.0-68.0

## Separate behavior, not modeled here

Glade's UserRole describe also lists `CreatedById` and `CreatedDate`, which
the native inventory lacks. Glade adds both to every object's describe. That
is a separate audit-field behavior, and the conformance test pins the
merge-base result.

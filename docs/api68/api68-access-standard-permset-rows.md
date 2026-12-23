# Standard permission set rows on Account and Contact

Capture paths are relative to `internal/apextest/testdata/conformance/`.

## Rule

A fresh org lists an Account or Contact `ObjectPermissions` or
`FieldPermissions` row when all of these hold:

1. The org shape is the captured plain Developer shape: a scratch
   definition with `"edition":"Developer"` and no features.
2. The API is 50.0 through 68.0. The permission set rows are the same at
   every captured API.
3. The row's parent is a permission set in the seeded inventory
   (`seeddata/permission_inventory.json`): a standard set
   (`IsOwnedByProfile = false`) or a profile-owned set. From API 63.0 the
   parent can also be a license; see below.
4. The row is in the captured list for that parent:
   - Standard sets: 65 object rows across 33 sets, and the field rows of
     `AncCrmIntegrationUser` (Account 28, Contact 25) and
     `FieldServiceMobileStandardPermSet` (Contact 4, read only).
   - Profile-owned sets: every set of the 33 profiles beyond System
     Administrator and Standard User lists the same 28 Account and
     19 Contact field rows as Standard User. Both `Authenticated Website`
     sets list them.
   - The two `Minimum Access` profiles list no field row.

No Account or Contact row has a profile ID as its parent. The seed no
longer adds the two legacy rows (`110000000000001`, Account, and
`0FP000000000001`, Account.Name) that were parented by the Marketing User
profile ID.

- NATIVE standard-permission-set-rows standard_permission_set_rows/org.tsv:2 anonymous 50.0
- NATIVE standard-permission-set-rows standard_permission_set_rows/org.tsv:3 anonymous 62.0
- NATIVE standard-permission-set-rows standard_permission_set_rows/org.tsv:4 anonymous 63.0
- NATIVE standard-permission-set-rows standard_permission_set_rows/org.tsv:5 anonymous 68.0

Through API 62.0 the org lists 121 object rows and 1749 field rows. The
grid's @IsTest probes observe the same per-set counts at every API from
50.0 to 68.0.

## License-parented object rows from API 63.0

From API 63.0 the org also lists 82 Account and Contact `ObjectPermissions`
rows whose `ParentId` is a `PermissionSetLicense` (prefix 0PL) or a
`UserLicense` (prefix 100). Their `Parent` is null. OPTOTAL is 203 at 63.0
and 68.0 and 121 at 50.0 and 62.0. A row is listed when all of these hold:

1. The row is one of the 82 captured rows, keyed by the license's
   `DeveloperName` or `LicenseDefinitionKey`
   (`licenseObjects` in `seeddata/standard_permission_set_rows.json`).
2. The class that runs the query is saved at API 63.0 or later (for
   anonymous Apex, the request's version). Below 63.0, or with no version,
   SOQL leaves the row out (`soql.licenseParentHiddenFromSOQL`). This
   covers static and dynamic queries and `COUNT()`.

The request's version does not decide. Anonymous Apex at 50.0, 62.0, 63.0
and 68.0, and an `@IsTest` class saved at each of those versions, get no
license rows from a helper saved at 62.0 and 82 from a helper saved at
68.0, with and without sharing.

The seed puts a license the inventory does not hold with its captured
label from the queried license inventories
(`permission_set_inventory/profile-links/permlicenses-67.json`). That adds
ten permission set licenses. Every user license was already seeded. The
access checks match `ParentId` against a user's permission sets and
profile, so these rows grant nothing.

- NATIVE standard-permission-set-rows standard_permission_set_rows/org.tsv:3 anonymous 62.0
- NATIVE standard-permission-set-rows standard_permission_set_rows/org.tsv:4 anonymous 63.0
- NATIVE standard-permission-set-rows standard_permission_set_rows/org.tsv:5 anonymous 68.0
- NATIVE license-parent-rows-helper-version license_parent_rows_helper_version/org.tsv:2 anonymous 50.0
- NATIVE license-parent-rows-helper-version license_parent_rows_helper_version/org.tsv:5 anonymous 68.0
- NATIVE license-parent-rows-helper-version license_parent_rows_helper_version/org.tsv:6 istest 50.0
- NATIVE license-parent-rows-helper-version license_parent_rows_helper_version/org.tsv:9 istest 68.0

## Analytics Cloud Integration User rows on deployed custom objects

Source deployment gives the Analytics Cloud Integration User profile-owned
set a Read and View All row on a custom object when all of these hold:

1. The object is a source custom object that gets the administrator's
   default row (declared name field, not a custom setting, not partial).
2. Its sharing model is ReadWrite or ControlledByParent.
3. The org holds that profile's profile-owned set, and the project does
   not deploy that profile.

- NATIVE grid recapture-loose-07816ca8|50.0, 62.0, 63.0, 68.0 (s2 objects)
- NATIVE grid recapture-loose-7d49ff43|50.0, 62.0, 63.0, 68.0 (s0 objects)

The grid deploys `SynthFlsParent__c` (ReadWrite) and `SynthFlsChild__c`
(ControlledByParent, master-detail to the parent). Other sharing models and
a deployed profile of that name have no native row and keep the merge-base
rows, the administrator's only.

## Field-level security that follows

The runtime already reads a shipped profile's field-level security from its
profile-owned set's field rows. It used this for Standard User. With the
rows seeded, the other shipped profiles get the same Account and Contact
grants. A read-only row is not updateable or creatable. A deployed custom
field with no row is denied.

- NATIVE runas-field-access standard_permission_set_runas_fls/org.tsv:2 istest 50.0
- NATIVE runas-field-access standard_permission_set_runas_fls/org.tsv:5 istest 68.0

The capture covers Contract Manager, Marketing User, Solution Manager,
Standard Platform User, Force.com - App Subscription User, Chatter Free
User and Minimum Access - Salesforce, plus Standard User.

## A deployed profile replaces the seeded row

A deployed profile's `fieldPermissions` entry replaces the field row its
profile-owned set held before the deploy when all of these hold:

1. The profile is a shipped profile the seed holds
   (`storage.SeededProfilePermissions`) and is not System Administrator.
2. The set held a row for that field before the deploy (a seeded row).
3. The entry is the first one for that field in the profile file.
4. The entry is readable, or is neither readable nor editable.

A readable entry keeps the row with the deployed Read and Edit flags. An
entry that is neither readable nor editable removes the row; the set still
lists other fields of the object, so the runtime denies the field. The
runner seeds the platform rows again after the deploy. Once the seed has
put a field row of an object on a profile-owned set, a later seed adds no
row for that set and object, so the removed row stays removed. The
two-profile field seed (`seeddata/profile_field_permissions.json`) does the
same for Standard User: while the org still holds any other Standard User
row of that seed, a removed row stays removed, whatever rows of the object
remain.

- NATIVE deployed-profile-field-permissions deployed_profile_field_permissions/org.tsv:2 anonymous 50.0
- NATIVE deployed-profile-field-permissions deployed_profile_field_permissions/org.tsv:3 anonymous 62.0
- NATIVE deployed-profile-field-permissions deployed_profile_field_permissions/org.tsv:4 anonymous 68.0
- NATIVE deployed-profile-field-permissions deployed_profile_field_permissions/org.tsv:5 istest 50.0
- NATIVE deployed-profile-field-permissions deployed_profile_field_permissions/org.tsv:6 istest 62.0
- NATIVE deployed-profile-field-permissions deployed_profile_field_permissions/org.tsv:7 istest 68.0

- NATIVE standard-user-unreadable-field-reseed standard_user_unreadable_field_reseed/org.tsv:2 anonymous 50.0
- NATIVE standard-user-unreadable-field-reseed standard_user_unreadable_field_reseed/org.tsv:4 anonymous 68.0
- NATIVE standard-user-unreadable-field-reseed standard_user_unreadable_field_reseed/org.tsv:5 istest 50.0
- NATIVE standard-user-unreadable-field-reseed standard_user_unreadable_field_reseed/org.tsv:7 istest 68.0
- NATIVE standard-user-editable-over-read-only-seed standard_user_editable_over_read_only_seed/org.tsv:5 istest 50.0
- NATIVE standard-user-editable-over-read-only-seed standard_user_editable_over_read_only_seed/org.tsv:7 istest 68.0

Standard User Account.Phone and Lead.Title, deployed neither readable nor
editable, list no row for the deployed set after the reseed and read `000`
under `System.runAs`. Case.Subject, deployed readable and not editable,
reads `100`. Standard User Case.AccountId, deployed readable and editable
over the seeded `10`, reads `111`.

Contract Manager Account.Phone and Standard User Account.Fax, deployed
readable and not editable, list `10` and read `100` under `System.runAs`.
Marketing User Contact.Title, deployed neither readable nor editable, lists
no row for the deployed set and reads `000`. The capture org had the
PublicSectorAccess and RecordTypes features and 3 or 4 profile-owned sets
per profile name. The tests compare the deployed set's own row: every
other native set keeps the seeded `11`.

Shapes with no native row keep the existing row and its flags: a System
Administrator entry that is readable, an entry editable but not readable,
and a field the set had no row for before the deploy (the deploy adds it as
before). A profile the seed does not ship gets the deployed row, as before.

## A System Administrator entry keeps its row

A deployed System Administrator `fieldPermissions` entry keeps the row of
the profile-owned set at its seeded flags, and the deploy records the entry,
when all of these hold:

1. The profile is System Administrator.
2. The set held a row for that field before the deploy (a seeded row).
3. The entry is the first one for that field in the profile file.
4. The entry is neither readable nor editable.

The org has one System Administrator profile-owned set. After the deploy it
still lists Contact.Title once, at `11`.

- NATIVE standard-profile-admin-field-row-owner standard_profile_admin_field_row_owner/org.tsv:2 anonymous 50.0
- NATIVE standard-profile-admin-field-row-owner standard_profile_admin_field_row_owner/org.tsv:3 anonymous 62.0
- NATIVE standard-profile-admin-field-row-owner standard_profile_admin_field_row_owner/org.tsv:4 anonymous 68.0
- NATIVE standard-profile-admin-field-denied-routes standard_profile_admin_field_denied_routes/org.tsv:2 anonymous 50.0
- NATIVE standard-profile-admin-field-denied-routes standard_profile_admin_field_denied_routes/org.tsv:3 anonymous 62.0
- NATIVE standard-profile-admin-field-denied-routes standard_profile_admin_field_denied_routes/org.tsv:4 anonymous 68.0

A field describe reads a recorded entry as `000` when all of these hold:

1. The code runs in an `@IsTest` method.
2. The user's profile is System Administrator: the running user, or an
   inserted administrator under `System.runAs`.
3. The access route is describe, typed or dynamic.
4. No assigned permission set other than the profile's own grants the field.

- NATIVE standard-profile-admin-field-denied-routes standard_profile_admin_field_denied_routes/org.tsv:5 istest 50.0
- NATIVE standard-profile-admin-field-denied-routes standard_profile_admin_field_denied_routes/org.tsv:6 istest 62.0
- NATIVE standard-profile-admin-field-denied-routes standard_profile_admin_field_denied_routes/org.tsv:7 istest 68.0

The same test reads Contact.Fax, which the profile does not list, as `111`,
and lists the Contact.Title row once at `11`.

Kept at the earlier outcome, with no native row for a change:

- `Security.stripInaccessible` in a test keeps the field. The rule reads
  the recorded entry on the describe route only.
- An assigned permission set that grants the field keeps the describe at
  `111`.
- Anonymous Apex lists Contact.Title in the describe map at `111`. Natively
  the map omits the field (rows 2 to 4 of
  `standard_profile_admin_field_denied_routes/org.tsv`, `D=absent`). This is
  a known difference, the same before and after this change.

## Not modeled

- The sets added since the original inventory (`HeadlessToolkitManage`,
  `AxlServiceC2CPermSet`, `C2CScsPermSet`, `IdentityWasmRefAppC2CPermSet`)
  carry every true checkbox of the capture. They come last in record ID order;
  natively two of the 54 standard sets come first and the rest in between
  (standard_catalog_additions/org.tsv).
- Analytics Cloud Integration User rows on custom objects with a Private,
  Read or other sharing model, and on objects a deployed profile of that
  name lists, are not captured.
- The ten seeded permission set licenses carry only their label and
  developer name. Status and license counts are not captured for them.
- The System Administrator runAs flags for CleanStatus, Tradestyle and an
  ungranted custom field differ from native the same way they did before
  this change.
- Object rows for objects other than Account and Contact are not captured.
- A removed System Administrator row of the two-profile field seed
  (`seeddata/profile_field_permissions.json`) is seeded again on the next
  reseed. A deploy never removes one. Natively an `@IsTest` that deletes the
  Contact.Department row reads the field as `000` afterwards; Glade reads
  `111`, as before this change.
- The native System Administrator set lists Contact.Fax three times
  (`standard_profile_admin_field_row_owner/org.tsv:2`). Glade lists it once.
- `PermissionSetLicense` lists 33 rows natively at every captured API and
  24 in Glade. The other nine licenses are not in the queried license
  inventories.
- A profile-owned set whose every seeded row of an object was removed is
  seeded again on the next reseed. No native row covers it.
  The legacy Case row `110000000000002` keeps its merge-base seed.
- `standard_catalog_additions/gaps.tsv` lists, line by line, what the capture of
  the sets and of `TimeSheetEntry` shows and Glade does not give: set descriptions, most rows of `C2CMcpServicePermSet`,
  org-wide row counts, the fields of `TimeSheetEntryChangeEvent`, names derived
  for unnamed child relationships, and the error for a `ReferenceRecordId` of
  another object type.
- The four sets added after the original inventory are seeded last. Natively
  `HeadlessToolkitManage` is first in Id order and the other three sit in the
  middle. Seeded Ids follow the position, so another place would change the Ids
  of orgs that are already saved.

## Where it applies

The seed runs in `storage.EnsureDeterministicPlatformData`, which every
route uses: Execute Anonymous, `@IsTest` runs, the test runner, the server
and the Visualforce and LWC hosts. A row the org already holds for the same
parent and object, or parent and field, keeps its place; the seed adds no
second row.

`scripts/generate_permission_inventory.py` builds
`internal/storage/seeddata/standard_permission_set_rows.json` from the
capture. It fails when the rows differ by API outside the license split,
when profile rows disagree with the existing profile seeds, or when a
license row names a license absent from the queried license inventories.

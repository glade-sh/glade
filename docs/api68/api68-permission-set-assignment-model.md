# PermissionSetAssignment lookup model

Scope: isolated synchronous saved tests and Execute Anonymous, run as the
default administrator of a plain Developer org with an empty namespace. The
observer and its helper share a source API. Beyond that, only one
`System.runAs` of an administrator and a synchronous trigger body are
covered, as the loaded insert section states. Nothing here covers runAs of
other profiles, nested runAs, async work, SeeAllData, flows, scratch
features or mixed source versions. Those keep their earlier behavior.

H means `internal/apextest/testdata/conformance/historical_lookup_debug`.
L means `internal/apextest/testdata/conformance/permission_set_assignment_loaded`.
R means `internal/apextest/testdata/conformance/permission_set_loaded_routes`.
N means `internal/apextest/testdata/conformance/permission_set_api_name_non_ascii`.
E means `internal/apextest/testdata/conformance/permission_set_loaded_route_edges`.
O means `internal/apextest/testdata/conformance/permission_set_loaded_route_other_admin`.

    NATIVE psa-lookup H/permission-set-assignment/org.tsv:2-7 istest 50.0-68.0
    NATIVE psa-loaded L/org.tsv:2-6 istest 50.0,62.0,66.0,67.0,68.0
    NATIVE psa-loaded-anon L/org.tsv:7-11 anonymous 50.0,62.0,66.0,67.0,68.0
    NATIVE psa-name R/org.tsv:2-4 istest 50.0,62.0,68.0
    NATIVE psa-name-non-ascii N/org.tsv:2-4 istest 50.0,62.0,68.0
    NATIVE psa-access-mode R/org.tsv:5-6 istest 62.0,68.0
    NATIVE psa-loaded R/org.tsv:7-9 istest 55.0,61.0,64.0
    NATIVE psa-loaded-runas R/org.tsv:10-11 istest 67.0,68.0
    NATIVE psa-loaded-trigger R/org.tsv:12-13 istest 62.0,68.0
    NATIVE psa-loaded E/org.tsv:3-6 istest 54.0,56.0,58.0,60.0
    NATIVE psa-loaded-runas-edges E/org.tsv:7,9 istest 66.0,68.0
    NATIVE psa-loaded-trigger-edges E/org.tsv:7-9 istest 66.0,67.0,68.0
    NATIVE psa-loaded-runas-other-admin O/org.tsv:2 istest 67.0

## Permission set API name

A PermissionSet insert or update fails the row with
`FIELD_INTEGRITY_EXCEPTION` on field `Name` when all of these hold:

1. The object is PermissionSet.
2. The statement supplies Name as a non-empty string.
3. The name has a character other than an ASCII letter, digit or
   underscore, does not start with a letter, ends with an underscore, or has
   two consecutive underscores.

The message is the native "API Name: The Permission Set API Name can only
contain underscores and alphanumeric characters. ..." text. Letters, digits
and single inner underscores are accepted. Both routes and every captured
API agree. The rule applies per row in bulk and partial DML, in system and
user mode, and inside runAs and a trigger.

Condition 3 covers non-ASCII characters. R rows 2-4 reject `Nomé` and N rows
2-4 reject eight more names (accented, sharp s, Cyrillic, CJK, full-width
digit, emoji) on insert and on update.

An empty name fails with `REQUIRED_FIELD_MISSING` and an 81-character name
with `STRING_TOO_LONG`, as before. Natively the empty-name message is
"Required fields are missing: [Name]"; Glade keeps its earlier message. No
row covers uniqueness. An update that does not supply Name is not checked.

This is why the PermissionSetId probe at 50.0-66.0 reports
`parentNames: FIELD_INTEGRITY_EXCEPTION`: the probe renames its parents to
`zz null probe` and `aa null probe`.

## Loaded constructor values

`newSObject(null, true)` in a saved test loads these values:

| Object | Field | Value | APIs | Checked on insert |
| --- | --- | --- | --- | --- |
| PermissionSetAssignment | IsRevoked | false | 62-68 | yes |
| PermissionSetAssignment | IsActive | false | 62-68 | yes |
| PermissionSetGroup | HasActivationRequired | false | 54-68 | no |
| PermissionSetGroup | Language | en_US | 50-68 | no |
| PermissionSetGroup | Status | Updated | 50-68 | yes |

HasActivationRequired is absent at 50.0 and loaded at 54.0, 55.0, 56.0,
58.0, 60.0 and 61.0 (E rows 3-6, R rows 7-8). APIs 51-53 have no fetched row
and keep the earlier shape, which omits it. At 54.0-56.0 the assignment
loads no IsRevoked natively (E rows 3-4, R row 7); Glade still loads it
there. IsRevoked is loaded at 58.0 and later, and IsActive at every captured
API from 54.0. The table's assignment APIs are those where Glade marks the
two flags for the insert check; below 62.0 both come from the earlier
catalog shape.

The check follows user-mode DML. `Database.insert` with
`AccessLevel.USER_MODE` fails the loaded group on `Status` even at 62.0, and
`AccessLevel.SYSTEM_MODE` saves it (R row 5). A plain insert
fails with `CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY` and the "fields being
inaccessible" message when all of these hold:

1. The route is one of:
   - a saved test outside runAs;
   - a saved test inside one `System.runAs` of a System Administrator with
     the en_US locale and language: its own user, whether the row was built
     inside or outside the block (R rows 10-11), or another administrator it
     inserted (E row 9 at 68.0, O row 2 at 67.0);
   - a synchronous trigger body that such a test fired outside runAs (R rows
     12-13, E rows 7-9).
2. The source API is 67.0 or 68.0. At 66.0 the runAs and trigger inserts
   save the group (E row 7), and at 62.0 the trigger insert saves it (R row
   12).
3. On the runAs and trigger routes, every frame runs at that one source
   API.
4. The row came from `newSObject(null, true)` and still holds an untouched
   checked value.

The fields are listed in table order: `IsRevoked,IsActive` for the
assignment and `Status` for the group. The check comes before the missing
set or group check, so every row of a bulk or partial insert fails the same
way. `with sharing` and `without sharing` classes fail alike (R rows 10-11).
A typed constructor, Execute Anonymous, and APIs before 67.0 do not check
these fields on a plain insert.

No row covers runAs as another administrator at 66.0, nested runAs, runAs
of other profiles, or a helper on another source API. Those keep their
earlier behavior, which saves the group and reports
`INVALID_CROSS_REFERENCE_KEY` for the assignment.

At 67.0-68.0 the PermissionSetGroupId probe therefore cannot create its
group. Its parent query finds fewer than two groups, and setup ends with
`parentFail`. The PermissionSetId probe's assignment insert reports the
loaded-field error instead of `INVALID_CROSS_REFERENCE_KEY`.

## Not modeled

- License and profile errors for the org's seeded permission sets.
- The describe-channel field set: the PermissionSet loaded field count, the
  PermissionSetGroup IsDeleted value, and the API 50.0 assignment shape.
- `put('Status', ...)` on a loaded group. Natively it throws
  SObjectException "Field Status is not editable" (R rows 10-11,
  loadedTouched); Glade accepts the put.
- The missing assignment IsRevoked at 54.0-56.0.
- Orgs with scratch features. The capture org enabled two features, and the
  loaded-default rules still apply only to the plain Developer shape.

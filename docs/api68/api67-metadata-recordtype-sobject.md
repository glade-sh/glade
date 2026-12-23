# Record type whose parent SObject is missing

Capture paths are relative to `internal/apextest/testdata/conformance/`.

## Rule

A project deploy is rejected when all of these hold:

1. The org shape is the captured plain Developer shape: a scratch
   definition with `"edition":"Developer"` and no features. Glade marks it
   with `project.PlainDeveloperObjectShape`.
2. The project's `sourceApiVersion` is 50.0 through 68.0.
3. A source-format record type sits at
   `objects/<Object>/recordTypes/<Name>.recordType-meta.xml`.
4. `<Object>` is spelled exactly as the standard object catalog spells it,
   is absent from the native plain Developer global describe, is not in the
   Account record type family, and is listed in
   `recordTypeParentRejectionCaptured`. Today that list holds only
   `BusinessLicenseApplication`.
5. The project declares no package dependency or shim, in `glade.yml` or
   in `sfdx-project.json` package directories.
6. The project declares nothing else for `<Object>`: no object, field,
   field set, validation rule, list view, compact layout or web link.

The deploy fails with:

    Unable to find the SObject type for the record type '<Object>.<Name>'

- NATIVE record-type-parent-missing record_type_parent_object/org.tsv:2 metadata-deploy 50.0
- NATIVE record-type-parent-missing record_type_parent_object/org.tsv:19 metadata-deploy 67.0
- NATIVE record-type-parent-missing record_type_parent_object/org.tsv:20 metadata-deploy 68.0
- NATIVE record-type-parent-present record_type_parent_object/org.tsv:21 metadata-deploy 50.0
- NATIVE record-type-parent-present record_type_parent_object/org.tsv:38 metadata-deploy 67.0
- NATIVE record-type-parent-present record_type_parent_object/org.tsv:39 metadata-deploy 68.0

Lines 2–20 are the missing parent at every API 50.0–68.0. Lines 21–39 are
the Account control at the same APIs.

## Where it applies

`validateProjectRecordTypeParents` (`internal/apextest/record_type_parent_object.go`)
runs in the two checked org builders:

- `buildProjectOrg` with `checked` set. This covers `glade test`, the
  `@IsTest` runner, the runtime cache and the debugger.
- `ApplyProjectProfileMetadata`. This covers `glade db`, `glade exec`
  (anonymous Apex) and `glade serve`.

`glade db` and `glade serve` report the error the same way they report
`PersonRecordTypeReferenceError`.

## Tests

- `TestRecordTypeParentObjectNativeConformance` (`internal/apextest`)
  replays all 38 rows through org construction, runtime construction and the
  test runner.
- `TestRecordTypeParentObjectBoundaries` (`internal/apextest`) has one case
  per condition.
- `TestRecordTypeParentObjectProjectLoaders` (`internal/gladecli`) replays
  rows 2, 19, 20, 21, 38 and 39 through the db, exec, DAP and serve loaders
  and a bound database.

## Merge-base behavior with no native row

Each of these loads as before and is pinned by a boundary case:

- Source API below 50.0.
- No scratch definition, a non-Developer edition, `PublicSectorAccess`, or
  any other feature.
- A parent present in the plain describe (Account).
- An undeclared custom parent.
- `PersonAccount`, which belongs to the Account record type family.
- Other standard objects absent from the plain describe (for example Quote).
  Their record type deploy is not captured.
- A parent folder spelled with different case.
- A project that declares the parent object or one of its fields.
- A project with a `glade.yml` managed package dependency or an
  `sfdx-project.json` packaged dependency.

These shapes keep merge-base behavior with no test:

- Legacy `.object` files with inline record types.
- The unchecked `OrgFromIndex` hosts (LWC and Visualforce dev hosts, the
  playground).

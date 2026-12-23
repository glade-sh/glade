# Capture request: unassigned BusinessLicenseApplication record type, other routes

**Status: answered 2026-12-17, then widened.** Two native captures
(capreq-api68-bla-rt and capreq-api68-bla-rt-dml, one scratch org each)
returned 380 rows at every API 50.0–68.0: the four cases below plus describe,
`Database.insert` (with and without allOrNone), `insert as user`, explicit
Category, explicit Category with RT, update to RT, an Account after-insert
trigger and a `$RecordType.DeveloperName` formula field. The rows are in
`internal/apextest/testdata/conformance/standard_recordtype_routes/` (org.tsv,
RUN-FACTS.txt, cases.tsv, sources), replayed by
`TestStandardRecordTypeRoutesNativeConformance`. The request text below is kept
as filed.

Branch `api68-bla-recordtype` models the native rows in
`internal/apextest/testdata/conformance/standard_recordtype_unassigned/org.tsv`.
Those rows cover one route: anonymous Apex calling a public class. In a
Developer scratch org, a BusinessLicenseApplication record type that no
profile or assigned permission set grants is not the running user's.

Glade applies that fact during org setup, so every route sees it. Two routes
have no BusinessLicenseApplication capture in this shape. For both, Glade now
follows the rules already captured for custom objects and Opportunity
(`record_type_visibility` rows), and `glade_after_change` in `cases.tsv` lists
the outcome. These rows confirm or correct that outcome.

## Org shape

Use the shape from the archived grid rows (`standard_recordtype_unassigned/RUN-FACTS.txt`):

- Developer scratch definition, features `PublicSectorAccess` and `RecordTypes`.
- Deploy `objects/BusinessLicenseApplication/recordTypes/RT.recordType-meta.xml`
  (Category: License default, Permit) and permission set `RTP` from the fixture
  project.
- Do **not** assign RTP and do not deploy a profile. `assign-permsets.txt` must be empty.
- Cleanup objects: BusinessLicenseApplication, RegulatoryAuthorizationType.

## Cases

`toplevel_*`: the BlaRtProbe method bodies as top-level anonymous source, with
`return` replaced by `System.debug`. No class call.

`istest_*`: an `@IsTest` class whose two methods run the same bodies and end
with `System.assert(false, <line>)`. Pin the class `<apiVersion>` to each API.

Expected native lines, one per case and API, in this form:

    R5|bla_rt|Category=License
    R5|bla_rt|EXC|Insert failed. First exception on row 0; first error: INVALID_CROSS_REFERENCE_KEY, Record Type ID: this ID value isn't valid for the user: <rtid>: [RecordTypeId]
    R5|bla_nort|EXC|Insert failed. First exception on row 0; first error: REQUIRED_FIELD_MISSING, Required fields are missing: [Category]: [Category]

Scrub record type IDs to `<rtid>` before committing.

## Use

If the rows match `glade_after_change`, add them to the fixture's `org.tsv`
and replay both routes in `TestStandardRecordTypeUnassignedNativeConformance`.
If they differ, the route-specific rule is a separate behavior and needs its
own branch.

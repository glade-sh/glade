# Saved Apex lookup model

Each observation below is scoped to an isolated synchronous saved test as
the default administrator of a plain Developer org. The namespace is empty.
The historical observer and its helper have the same source API. The helper
runs without sharing. It uses default DML and dynamic SOQL unless noted.
The default data mode changes from system to user at 67. Explicit system
access bypasses user field checks. The captures establish no new sharing
grants. They do not cover runAs, async work, SeeAllData, flows, anonymous
Apex or extra features. The territory member probes below also cover a
before-insert trigger, a callback through an older helper, a before-save
flow, runAs of the running user and a non-test class at the test's API.
Unless marked anonymous, the rules below apply to isolated synchronous
saved tests as the default administrator of a plain Developer org.
The namespace is empty.
The observer and its helper have the same source API. The historical helper
runs without sharing. It uses default DML and dynamic SOQL unless noted.
The default data mode changes from system to user at 67. Explicit system
access bypasses user field checks. The captures establish no new sharing
grants. They do not cover runAs, async work, SeeAllData, triggers, flows,
anonymous Apex, extra features or mixed source versions. The capacity rule
below adds runAs, a LiveAgent and LiveMessage org and anonymous describe.
The letterhead content check also has saved test rows with runAs and a
62.0 helper called from a newer test.
grants. Apart from the queue rows and the anonymous rows below, they do
not cover runAs, async work, SeeAllData, triggers, flows, anonymous Apex,
extra features or mixed source versions. The anonymous rows cover direct
execution on a plain Developer org. The capacity rule below adds runAs,
a LiveAgent and LiveMessage org and anonymous describe.
grants. Apart from the queue rows below, they do not cover runAs, async
work, SeeAllData, triggers, flows, anonymous Apex, extra features or mixed
source versions. The capacity rule below adds runAs, a LiveAgent and
LiveMessage org and anonymous describe.

Paths starting with H are under
`internal/apextest/testdata/conformance/historical_lookup_debug`.
N means `internal/apextest/testdata/conformance`. The tables in H are the
saved captures from revision `1ef0e9d3b1`. Each component includes its own
inputs. A citation to another component can be resolved on the branch
listed below for that component. The reference table moves the two saved surfaces out of the general
schema fixture and quotes the JSON column. Line numbers count the header.

## Lookup metadata

Use the saved field descriptor at the executing API. The reference list is
ordered. A single target does not imply that namePointing is false.
FeedComment.FeedItemId has the ordered targets in the reference table.
ThreatDetectionFeedback.UserId points to User and is name-pointing. Neither
facet implies permission to query or write. Project declarations take
precedence over supplemental catalog facts.

    NATIVE reference-targets H/saved-references/org.tsv:21-39 saved 50-68
    NATIVE name-pointing H/saved-references/org.tsv:2-20 saved 50-68
    NATIVE user-reference H/threat-feedback-user/org.tsv:2-4 saved 62,67,68
    NATIVE feed-traversal H/feed-comment-parent/org.tsv:2-3 saved 68

## Constructor and field origin

The loaded null-record-type constructor supplies values in addition to
ordinary writable inputs. The saved user-mode insert checks untouched
read-only defaults in native field order before ordinary required-field
validation. A blank constructor supplies no such inputs. Assignment replaces
the implicit origin. No parent or child identifier selects the field check.
The constructor table records each value, API, access mode and denial rank.
Its explicit user-mode observations use partial list inserts. The other
controls use a default statement or a default partial insert. The scalar
comment control is separate from the list tests. At 67 and 68 an implicit
comment input fails access before the editor is checked.

CampaignMember loads the opt-out, response and do-not-call flags.
ProductServiceCampaignItem loads New and the read-only category None.
Asset checks HasLifecycleManagement. ProductItem and ProductTransfer check
IsProduct2Serialized. Transfer also checks ShipmentStatus and, from API 54,
Product2TransferRecordMode. ReturnOrder loads Activated. WorkOrder checks
the maintenance flag, status category and closed flag. Event checks the
group type and the five recorded flags. The table also covers workspace,
deployment, maintenance, recommendation, assignment, swarm and capacity
fields. Group loads the current owner. PermissionSetGroup, workspace
permission, Workload and LiveChatTranscript have their own loaded defaults.
FinanceTransaction checks CreationMode in default user mode. The template
builder still needs TemplateStyle after loading defaults.

    NATIVE loaded-fields H/read-only-inputs/org.tsv:2-677 saved 50-68
    NATIVE campaign-status H/campaign-defaults/org.tsv:2-20 saved 50-68
    NATIVE owner H/owner-default/org.tsv:2-20 saved 50-68
    NATIVE permission-status H/parent-defaults/org.tsv:2-134 saved 50-68
    NATIVE serialized-product H/late-defaults/org.tsv:74-77 saved 68
    NATIVE asset H/asset-insert-defaults/org.tsv:2-5 saved 62,66-68
    NATIVE campaign H/campaign-item-parent/org.tsv:2-5 saved 68
    NATIVE product H/lookup-product-parents/org.tsv:2-9 saved 68
    NATIVE return H/return-order-parent/org.tsv:2-13 saved 62,67,68
    NATIVE parents H/loaded-lookup-parents/org.tsv:2-31 saved 68
    NATIVE children H/lookup-child-insert/org.tsv:3-21,23-28 saved 68
    NATIVE child-access H/lookup-child-access/org.tsv:2-7 saved 67-68
    NATIVE finance N/nulls_order_lookup_insert_defaults/org.tsv:142-145,150-153 saved 67-68
    NATIVE template H/email-template-parent/org.tsv:2-4 saved 62,67,68
    NATIVE loaded-comment H/feed-editor/org.tsv:20-21,24-25,28-29,32-33 saved 67-68

The Glade storage contract distinguishes declared fields before applying catalog
overlays, even when the configured value equals a stock value. A complete
snapshot owns its fields. Preserve installed records and lazy spread membership.
snapshot owns its fields. Recording ownership alone leaves saved describe
defaults in effect. The existing field policy and versioned inventory inputs
still determine which fields override those defaults.
Preserve installed records and lazy spread membership.
A describe or a query must not install stock records in the source org.
These are local invariants. No Salesforce row measures a Go storage layout.

## Readable setup inventory

An empty isolated test can still select stock parent rows. The saved counts
are four CaseFeed posts, one workspace, three library permissions, five
folders, nine calendars, 417 list views and 21 application definitions
(17 from 67). Use synthetic identities and the stock descriptive attributes.
The outbound engagement template view is queryable from 63 and can be
empty. A real installed view or populated table keeps its own rows. The
captured parent queries are default dynamic queries. Folder inventory
also has an inline control. No new explicit access-mode grants follow.
(17 from 67). Use synthetic identities. Only the folder and library rows
carry captured attributes; calendar, list view, application definition and
feed rows answer counts and Id selections only. Counts apply at the
captured APIs. At 62 only the first two rows by Id are captured. Aggregates,
uncaptured fields, other APIs and a feed whose parent table has rows keep
the empty result.
From API 63 the outbound engagement template parent lookup can iterate
an empty view. Every saved frame uses the same source API. The helper
runs without sharing and iterates SObjects directly from a default
Database.query call. It reads only the first Id in ascending Id order,
without filters, aggregation, locks or an offset. An installed view keeps
its own rows. Folder inventory also has an inline control. No new explicit
access-mode grants follow.

Salesforce rejected all six additional saved statement fragments before
execution. The rows establish no runtime result for list assignment,
a mixed-version relay, COUNT(Id), FOR UPDATE, a helper with sharing or
a filtered lookup. Local controls preserve ordinary object availability
for those calls.

    NATIVE outbound-compile N/outbound_template_queries/org.tsv:2-7 istest 68.0

    NATIVE setup H/setup-inventory/org.tsv:2-10 saved 62,67,68
    NATIVE library H/library-member-setup/org.tsv:2 saved 68
    NATIVE folder H/email-template-parent/org.tsv:2-4 saved 62,67,68
    NATIVE outbound H/outbound-template-parent/org.tsv:2-7 saved 62,63-68
    NATIVE stock-counts H/stock-counts/org.tsv:2-41 saved 50,51,55,58,59,63,65-68
    NATIVE library-attributes H/stock-library/org.tsv:2-58 saved 50-68
    NATIVE folder-attributes H/stock-folder/org.tsv:2-20 saved 50-68

## Lookup writes and insert validation

* DevopsRequestInfo is absent at 64. At 65–68 the observer assigns
  null or an existing parent Id by field name. A default list insert
  persists those inputs. Dynamic SOQL can select the reference and
  optionally order by it. The six orderings use ordinary lookup and
  null ordering. Assignment origin belongs to each row separately.
* PayGroupId becomes an input on ServiceResource at 66. Assignment does
  not supply RelatedRecordId. Reusing one user on the system retry violates
  uniqueness. The failed insert establishes no successful write or unsaved get.
* A named loaded EnhancedLetterhead needs header or footer content.
  With neither, insertion reports FIELD_INTEGRITY_EXCEPTION. A header set
  back to null counts as absent. The check covers one-row and three-row
  default lists, a list mixed with populated letterheads or with Account,
  a List.deepClone copy, a record built inside runAs or by an older-version
  helper. A loaded record that clear() empties, the original or a shallow
  SObject.clone of it, raises an Internal Salesforce Error instead. The test
  cannot catch it. The captures cover the default list statement, with error
  code 1709832719, and the partial scalar Database.insert, with code
  1133912313. They cover clone with no arguments, with preserveId, of an
  empty loaded original and of a clone; a typed target; a copy built in
  runAs or by a 62.0 helper; with and without sharing; lists of 1, 2 and 3
  cleared rows mixed with an empty loaded row; an explicit or restored null
  header and a typed null footer; and APIs 50, 55, 58 and 60 to 68. A deep
  copy anywhere in the clone chain before clear(), by SObject.clone with
  isDeepClone set or by List.deepClone, keeps FIELD_INTEGRITY_EXCEPTION.
  A copy of a cleared record, inserted without another clear(), raises an
  uncatchable System.UnexpectedException. A shallow clone, at any depth,
  reports Salesforce System Error code -1187295299 on both routes. A deep
  SObject.clone reports code -1845616714 on both routes, at APIs 50 to 68.
  On the list statement the first copy, shallow or deep, gives the
  statement's fault even when cleared originals, populated letterheads or
  other objects come before it, at any list length; with no copy, a
  cleared original gives 1709832719. This holds for explicit and restored
  null content, two-argument and preserve-all clones, typed lists, writers
  with, without and inherited sharing, and records prepared inside runAs.
  List.deepClone of a list that holds a cleared record with only a Name
  fails itself, before any insert, with an uncatchable null-delegate
  System.UnexpectedException. It fails in a test class, in @TestSetup and
  in a non-test helper class the saved test calls, whatever the helper's
  sharing declaration or overload, when every frame has the test's API.
  In an invocable action that Flow.Interview.start runs, at API 68 with an
  API 68 Flow, start() raises a catchable System.FlowException "An Apex
  error occurred: System.UnexpectedException: ...". Comparing the caught
  message to the visible text fails. Glade uses the same line ending as
  other unhandled Apex actions. The interview export does not identify
  the final characters. The captured actions include a single record,
  two or four references to the same record and an Account followed by
  the record. They cover default and explicit Flow modes, sharing,
  setup, preparation in runAs, and one or two synchronous helpers.
  Inside one System.runAs block of the running user, a cleared original
  also faults on the partial scalar Database.insert.
* Every captured case ran all of its classes at the row API: the capture
  tool sets each class's apiVersion to the row API, and class_api reports
  it. The relay and factory rows of the copy matrix, and the API 68
  relayed and factory lists of letterhead_copy_interviews/org.tsv:10
  (requested with a 60.0 bridge, run at 68.0), follow the one-API rule:
  the first copy gives the statement's fault, also when a cleared
  original comes first or a cleared Account copy comes last. A statement
  that runs through a frame at another API, and a row cleared, shallow-
  or deep-copied through one, keep ordinary DML and List.deepClone.
  List.deepClone in anonymous Apex, in a
  trigger, inside runAs or through a frame at another API, in an action at
  another API or run by a record-triggered, event-triggered or sub- Flow,
  the other insert routes, and other shapes, routes, users or nesting
  inside runAs have no row and keep the merge-base outcome.
* Missing FeatureType on OrgMetric and missing OrgMetricId on the dependent
  scan summary report INSUFFICIENT_ACCESS_ON_CROSS_REFERENCE_ENTITY.
  With neither, insertion reports FIELD_INTEGRITY_EXCEPTION.
* At 62, 67 and 68 the helper inserts a homogeneous List<SObject> built
  with newSObject(null, true). The OrgMetric has no FeatureType and the
  OrgMetricScanSummary has no OrgMetricId. Neither has caller assignments.
  Both inserts report INSUFFICIENT_ACCESS_ON_CROSS_REFERENCE_ENTITY.
  Every active Apex frame uses the same API. The inserting helper runs
  without sharing and no automation runs on the target.
* The OrgMetric result is the same at 62, 67 and 68 when the test class
  itself inserts the row: after List.deepClone(), after
  Security.stripInaccessible(CREATABLE), with DML options applied, and
  during @TestSetup. At 68 it is also the same when a 66 factory builds the
  row and returns before the insert.
* An OrgMetricScanSummary given an OrgMetricId, null or not, and then
  cleared ends the test with an uncatchable Internal Salesforce Error at
  62, 67 and 68. This holds for two such rows in one list, for a typed
  field assignment, and with a catch (Exception) handler. No handler runs.
* A no-argument List.deepClone() copy of one such row, written only by
  put('OrgMetricId', null) before clear(), ends the test with a
  System.UnexpectedException at 62, 67 and 68 when the returned list is
  inserted. Neither a DmlException nor a catch (Exception) handler
  catches it, and Test.startTest()/stopTest() around the helper does not
  change it. The rows do not
  show whether deepClone() or the insert raises it; Glade raises it at the
  insert, on the same route.
* Enqueuing tests during the saved test reports CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY
  for every row, including a blank row and an existing class. A reference of
  the wrong type reports FIELD_INTEGRITY_EXCEPTION first. The rejection holds
  in runAs of the same user, from a non-test helper, with sharing, with extra
  org features and through an API 67 callback. A dynamic put of Status
  throws `Field Status is not editable` from API 62.
  A disabled work capacity feature rejects usage with FIELD_INTEGRITY_EXCEPTION
  after accepting the territory input.
* A blank comment on a stock CaseFeed post succeeds. Supplying the editor
  gives UNKNOWN_EXCEPTION. At 67 and 68 loaded comment fields fail access
  first. The partial scalar control does not establish the sweep batch result.
  after accepting the territory input. An inactive territory with a missing
  resource reports INVALID_FIELD before the missing-resource error.
* A blank comment on a stock CaseFeed post succeeds. Supplying the editor
  gives UNKNOWN_EXCEPTION. At 67 and 68 a comment built with loaded
  defaults gives CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY, with or without the
  editor. The partial scalar control does not establish the sweep batch result.
  The rows build the comment with Schema newSObject and write only the
  post, the body and the editor, in a test whose call stack has one API
  version, at 50, 66, 67 and 68. A typed constructor, a clone, other
  written fields, mixed-version calls and other versions keep the
  ordinary insert. The stock post comes from a default dynamic select of
  the Id alone, before any comment. It resolves as the comment's parent
  only on that captured insert, while no post has been inserted. Other
  insert routes, lists, other written fields and inserts after a real
  post keep the ordinary reference check. A select of another column, a
  select after a reply, static SOQL and Database.countQuery keep the
  empty feed. Delete of the stock post takes the ordinary path for an
  identity storage does not hold. The saved 68 countQuery of four posts
  is a known gap.

The request, resource, metric, queue, territory and capacity insert
observations use direct list statements. The letterhead observations
cover default list statements and scalar partial inserts. The comment
observer uses a scalar partial insert. The system retry rows below
use an explicit system statement. They report the same queue and
inactive-territory errors at 50 through 68. The disabled-capacity
error begins at 55, when the reference becomes available. The
default-mode setup traces below show the sampled versions separately.
No row establishes a list-length requirement.

The capacity rule is narrower than the other insert rules. Every capacity
row inserts one statement of three rows: an explicit-null ServiceTerritoryId
first, then two rows that reference live ServiceTerritory parents. The org
lacks the Work Capacity feature. The rows cover a plain Developer org and one
with LiveAgent and LiveMessage, default and explicit system DML, and
System.runAs for the same administrator. The running user's profile is named
`System Administrator`; a renamed or translated administrator profile keeps
the merge-base outcome. Only the first 160 characters of the message are
native: they end in `disabled. Enab`. A single row, two rows, only null rows,
a null after the live rows, an omitted territory before the null, a deleted
territory and an oversized text value have no native row. They keep the
merge-base outcome.

Describe and dynamic access see ServiceTerritoryId from 55 in saved tests
and anonymous Apex. That covers dynamic SOQL that selects or filters on the
field, and dynamic `get` and `put`. No row compiles a typed reference to it before 59, so
compiled source keeps the merge-base introduction at 59.

    NATIVE request H/request-info-parent/org.tsv:2-6 saved 64-68
    NATIVE pay-group H/service-resource-pay-group/org.tsv:2-5 saved 65-68
    NATIVE repeated-user N/nulls_order_required_lookup/org.tsv:4556,4823,5094 saved-system 66-68
    NATIVE letterhead-content H/letterhead-content/org.tsv:2-20 saved 50-68
    NATIVE content H/letterhead-parent/org.tsv:2-4 saved 62,67,68
    NATIVE letterhead-shapes N/letterhead_insert_boundaries/org.tsv:2-4,8-27 istest 62,67,68
    NATIVE letterhead-clearedclone N/letterhead_insert_boundaries/org.tsv:5-7 istest 62,67,68
    NATIVE letterhead-clearedclone-routes N/letterhead_cleared_clone_shapes/org.tsv:2-4 istest 62,67,68
    NATIVE letterhead-clearedclone-forms N/letterhead_cleared_clone_shapes/org.tsv:5-7 istest 62,67,68
    NATIVE letterhead-clearedclone-origin N/letterhead_cleared_clone_shapes/org.tsv:8-9 istest 67,68
    NATIVE letterhead-clearedclone-apis N/letterhead_cleared_clone_shapes/org.tsv:10-18 istest 50,55,58,60,61,63-66
    NATIVE letterhead-clear-chain N/letterhead_clear_chain/org.tsv:2-16 istest 62,67,68
    NATIVE letterhead-cleared-copies N/letterhead_cleared_copies/org.tsv:2-10 istest 62,67,68
    NATIVE letterhead-cleared-copies-apis N/letterhead_cleared_copies/org.tsv:11-14 istest 50,58,61,66
    NATIVE letterhead-cleared-copy-apis N/letterhead_cleared_copy_apis/org.tsv:2-6 istest 50,58,61,62,66
    NATIVE letterhead-statement-copies N/letterhead_statement_copies/org.tsv:2-13 istest 62,67,68
    NATIVE letterhead-deep-statement N/letterhead_deep_statement/org.tsv:2-4 istest 62,67,68
    NATIVE letterhead-helper-sharing N/letterhead_helper_sharing/org.tsv:2-4 istest 62,67,68
    NATIVE letterhead-copy-apis N/letterhead_copy_matrix/org.tsv:2-17 istest 50-61,63-66
    NATIVE letterhead-copy-axes N/letterhead_copy_matrix/org.tsv:18-35 istest 62,67,68
    NATIVE letterhead-copy-flow-interview N/letterhead_copy_matrix/org.tsv:36 istest 68
    NATIVE letterhead-copy-test-setup N/letterhead_copy_matrix/org.tsv:37-39 istest 62,67,68
    NATIVE letterhead-copy-interviews N/letterhead_copy_interviews/org.tsv:2-9 istest 68
    NATIVE letterhead-mixed-list N/letterhead_copy_interviews/org.tsv:10 istest 68
    NATIVE unhandled-apex-action N/automation_residual_paths/org.tsv:778-780 istest 68
    NATIVE metrics H/metrics-parent/org.tsv:2-4 saved 62,67,68
    NATIVE metric-routes N/saved_metric_insert_routes/org.tsv:2-4,8-17 istest 62,67,68
    NATIVE scan-cleared N/saved_metric_insert_routes/org.tsv:5-7 istest 62,67,68
    NATIVE scan-cleared-shapes N/saved_metric_insert_cleared/org.tsv:2-7,11-16 istest 62,67,68
    NATIVE scan-cleared-deep-clone N/saved_metric_insert_cleared/org.tsv:8-10 istest 62,67,68
    NATIVE queue H/queue-child/org.tsv:2 saved 68
    NATIVE queue-runAs N/nulls_order_remaining_lookup/org.tsv:6,194,3598 saved-system 62,67,68
    NATIVE queue-rows N/apex_test_queue_insert/org.tsv:2-4,8-18 saved 62,67,68
    NATIVE status-put N/apex_test_queue_insert/org.tsv:5-7 saved 62,67,68
    NATIVE capacity H/capacity-child/org.tsv:2 saved 68
    NATIVE territory H/territory-member-parent/org.tsv:2-4 saved 62,67,68
    NATIVE comment H/feed-editor/org.tsv:2-33 saved 50,66-68
    NATIVE queue N/nulls_order_required_lookup/org.tsv:7,280,553,826,1099,1372,1644,1916,2188,2459,2730,3001,3272,3539,3810,4081,4352,4623,4890 saved-system 50-68
    NATIVE territory N/nulls_order_required_lookup/org.tsv:215,488,761,1034,1307,1580,1852,2124,2396,2667,2938,3209,3477,3747,4018,4289,4560,4828,5098 saved-system 50-68
    NATIVE capacity N/nulls_order_required_lookup/org.tsv:1614,1886,2158,2429,2700,2971,3242,3509,3780,4051,4322,4593,4860,5131 saved-system 55-68

### Territory member inserts

In default and system list inserts at APIs 50 through 68, an inactive
territory reports `INVALID_FIELD` before the missing resource error.
In the default-mode probes at APIs 62, 67 and 68, an out-of-range
`EffectiveEndDate` takes precedence and reports `FIELD_INTEGRITY_EXCEPTION`.
The inactive territory error still applies when the start date is also
missing, when the resource is explicitly null and in a class declared
`with sharing`. The other probes run without sharing.

At API 68 the same territory error occurs when a before-insert trigger
sets the lookup from an inline query. It also occurs when the API 68 test
calls an API 62 helper that calls back into the API 68 class for the
insert. The test entry and the code executing the insert share an API.

In the same default-mode probes, three field input errors also precede the
inactive territory. A latitude outside 90 reports
`NUMBER_OUTSIDE_VALID_RANGE`. A lookup holding an id of another object
reports `FIELD_INTEGRITY_EXCEPTION`. A value outside a restricted picklist
reports `INVALID_OR_NULL_FOR_RESTRICTED_PICKLIST`. The catalog has no
`TerritoryType` values, so Glade uses the documented set P, R and S.
An end date before the start date keeps `INVALID_FIELD`. In a list with an
active territory first, the inactive row still reports `INVALID_FIELD` and
the active row reports `REQUIRED_FIELD_MISSING`. At API 68 a before-save
flow that assigns the lookup keeps `INVALID_FIELD`. Outside the inactive
territory, the same field errors keep the earlier required-field result.
The bounds hold for both signs and for either coordinate alone. The codes
P, R and S pass in any case; `Primary` and `Secondary` fail.
`GeocodeAccuracy` and `TravelModeId` follow the same rules. In one row a
`TerritoryType` value error precedes a `Latitude` error of either sign and
an `OperatingHoursId` type error, also with a longitude error, reversed
dates, a bad `GeocodeAccuracy` or a `TravelModeId` type error in the same
row. Several bad lookups report the first by field name, so
`OperatingHoursId` precedes `TravelModeId`. A `TerritoryType` error with a
`TravelModeId` error alone is not captured and keeps the lookup error. The
same precedence holds with sharing, in the second of two rows and in three
rows, with a before-save flow origin, through a callback relay and for a
dynamic SObject. At every API from 50 to 68 the whole rule, field input
errors and then the inactive territory, also applies inside System.runAs of
the running user, of another administrator and in nested blocks, and when a
non-test class runs the insert, with or without sharing, directly or
through another non-test class, also inside runAs, for 2 and 3 rows, a
dynamic SObject and a before-save flow origin. Every class in those rows
has the test's API. At every API from 50 to 66 it also applies inside runAs
of a Standard User, in the test class and in non-test classes with and
without sharing. At 67 and 68 that Standard User insert throws
System.TypeException "DML operation INSERT not allowed on
ServiceTerritoryMember", with or without a flow. Glade grants that user
create on the object and no row shows its describe, so Glade keeps the
missing resource there. A class at another API, runAs of a Package.Version,
other non-administrator cells and APIs below 50 keep the missing resource
on these routes. Any
other pairing, such
as another restricted picklist or `Longitude`, keeps a coordinate error
before a lookup type error before a picklist error. A coordinate error
precedes reversed dates. Each row of a list
reports its own result, also with sharing and with a flow-assigned
territory.

    NATIVE territory N/nulls_order_standard_lookups_followup/org.tsv:219,497,785,1076,1367,1658,1949,2240,2531,2822,3113,3404,3695,3986,4277,4568,4859,5150,5441 saved 50-68
    NATIVE territory-date-range N/saved_territory_member_insert/org.tsv:2-4 istest 62,67,68
    NATIVE territory-missing-start N/saved_territory_member_insert/org.tsv:5-7 istest 62,67,68
    NATIVE territory-before-insert N/saved_territory_member_insert/org.tsv:8 istest 68
    NATIVE territory-callback N/saved_territory_member_insert/org.tsv:9 istest 68
    NATIVE territory-with-sharing N/saved_territory_member_insert/org.tsv:10-12 istest 62,67,68
    NATIVE territory-null-resource N/saved_territory_member_insert/org.tsv:13-15 istest 62,67,68
    NATIVE territory-latitude-range N/saved_territory_member_field_order/org.tsv:2-4 istest 62,67,68
    NATIVE territory-lookup-type N/saved_territory_member_field_order/org.tsv:5-7 istest 62,67,68
    NATIVE territory-restricted-picklist N/saved_territory_member_field_order/org.tsv:8-10 istest 62,67,68
    NATIVE territory-reversed-dates N/saved_territory_member_field_order/org.tsv:11-13 istest 62,67,68
    NATIVE territory-mixed-rows N/saved_territory_member_field_order/org.tsv:14-16 istest 62,67,68
    NATIVE territory-before-save-flow N/saved_territory_member_field_order/org.tsv:17 istest 68
    NATIVE territory-coordinate-bounds N/saved_territory_member_field_errors/org.tsv:2-4 istest 62,67,68
    NATIVE territory-type-value-set N/saved_territory_member_field_errors/org.tsv:5-7 istest 62,67,68
    NATIVE territory-other-field-errors N/saved_territory_member_field_errors/org.tsv:8-10 istest 62,67,68
    NATIVE territory-several-field-errors N/saved_territory_member_field_errors/org.tsv:11-13 istest 62,67,68
    NATIVE territory-field-error-later-row N/saved_territory_member_field_errors/org.tsv:14-16 istest 62,67,68
    NATIVE territory-field-error-origin N/saved_territory_member_field_errors/org.tsv:17-19 istest 62,67,68
    NATIVE territory-type-precedence-values N/saved_territory_member_type_precedence/org.tsv:2-4 istest 62,67,68
    NATIVE territory-type-lookup-pair N/saved_territory_member_type_precedence/org.tsv:5-7 istest 62,67,68
    NATIVE territory-type-precedence-routes N/saved_territory_member_type_routes/org.tsv:2-4 istest 62,67,68
    NATIVE territory-member-route-edges N/saved_territory_member_route_edges/org.tsv:2-4 istest 62,67,68
    NATIVE territory-member-route-adjacent N/saved_territory_member_route_matrix/org.tsv:2-4 istest 61,63,66
    NATIVE territory-member-route-matrix N/saved_territory_member_route_matrix/org.tsv:5-7 istest 62,67,68
    NATIVE territory-member-standard-user N/saved_territory_member_standard_user/org.tsv:2 istest 62
    NATIVE territory-member-route-adjacent-grid N/saved_territory_member_route_grid/org.tsv:2-4 istest 61,63,66
    NATIVE territory-member-route-far N/saved_territory_member_route_grid/org.tsv:5-7 istest 60,64,65
    NATIVE territory-member-standard-grid N/saved_territory_member_route_grid/org.tsv:8 istest 62
    NATIVE territory-member-standard-adjacent N/saved_territory_member_route_grid/org.tsv:9-11 istest 61,63,66
    NATIVE flow-create-lookup-order N/flow_create_lookup_order/org.tsv:2-4 istest 62,67,68
    NATIVE capacity N/nulls_order_standard_lookups_followup/org.tsv:2279,2570,2861,3152,3443,3734,4025,255,4316,4607,4898,5189,533,5480 saved 55-68
    NATIVE capacity N/nulls_order_remaining_lookup/org.tsv:1975,2176,2377,2578,2779,179,2980,3181,3382,3583,367,3784 saved-system-runas 57-68
    NATIVE capacity N/nulls_order_remaining_lookup/workcapacity-feature-disabled/org.tsv:2-4 saved-system-runas 58,62,68
    NATIVE capacity-describe N/standard-lookup-field-membership/org.tsv:27 saved 54
    NATIVE capacity-describe N/capacity_describe_membership/org.tsv:2-4 anonymous 55,56,58
    NATIVE capacity-dynamic N/capacity_field_access/org.tsv:2-7 saved 55,56,58
    NATIVE capacity-dynamic N/capacity_field_access/org.tsv:8-13 anonymous 55,56,58

## Saved request operations

The API 67 helper selects only Id and orders by ParentRequestInfoId.
The helper labels the null parent N and the lower and higher parent Ids
L and H. NULLS FIRST and ASC return NLH. NULLS LAST returns LHN, DESC
returns NHL and DESC NULLS LAST returns HLN. The sort key stays outside
the result. The observation covers a default dynamic query of live rows
by Id at that source API.

    NATIVE lookup-order N/nulls_order_standard_lookups/org.tsv:545 saved 67.0

The six saved test classes run at each source API from 65 through 68.
The replay uses the isolated Developer administrator context above.
The field comes from the saved inventory only when the live definition
has no declared or configured field and no complete field snapshot.
The insert target has no flow rules and no before or after insert triggers.

* With the lookup selected, a filter on ParentRequestInfo.Id matches
  the parent with a null reference. ALL ROWS includes a deleted parent.
* Assignment succeeds in an inner helper with omitted sharing called
  from a with sharing test. The other probes run without sharing.
* A typed read sees a dynamically assigned parent Id before insert.
  A dynamic null assignment returns the prior User Id supplied to a
  typed constructor.
* Every captured insert saves the dynamic input: the scalar and list
  statements, Database.insert(record), Database.insert(list) for one row,
  and Database.insert(record, false) or (list, false) with a parent Id or
  null, on a record from
  newSObject(null, true) or new DevopsRequestInfo(). SObject.get with the
  exact field name returns an assigned parent Id on the original row
  before insert. Each original assertion expected the earlier
  local value. Salesforce reported inserted or equal, so the regression
  tests compare the complete failed assertions.

    NATIVE request_path_filter N/saved_request_operations/org.tsv:2-5 istest 65.0-68.0
    NATIVE request_sharing_helper N/saved_request_operations/org.tsv:6-9 istest 65.0-68.0
    NATIVE request_typed_read N/saved_request_operations/org.tsv:10-13 istest 65.0-68.0
    NATIVE request_put_previous N/saved_request_operations/org.tsv:14-17 istest 65.0-68.0
    NATIVE request_partial_insert N/saved_request_operations/org.tsv:18-21 istest 65.0-68.0
    NATIVE request_deleted_read N/saved_request_operations/org.tsv:22-25 istest 65.0-68.0
    NATIVE request_scalar_statement N/saved_request_insert_shapes/org.tsv:2-5 istest 65.0-68.0
    NATIVE request_partial_linked N/saved_request_insert_shapes/org.tsv:6-9 istest 65.0-68.0
    NATIVE request_default_scalar N/saved_request_insert_shapes/org.tsv:10-13 istest 65.0-68.0
    NATIVE request_partial_list N/saved_request_insert_shapes/org.tsv:14-17 istest 65.0-68.0
    NATIVE request_blank_partial N/saved_request_insert_shapes/org.tsv:18-21 istest 65.0-68.0
    NATIVE request_dynamic_get N/saved_request_insert_shapes/org.tsv:22-25 istest 65.0-68.0
    NATIVE request_default_list N/saved_request_insert_list/org.tsv:2-5 istest 65.0-68.0

No row covers cloned rows, DMLOptions on the row or as an argument,
explicit access levels, insert as user or system,
Database.insert(rows, true) or multi-row Database lists. Those routes
keep the merge-base insert, which rejects the undeclared field. A dynamic
read after a null input, on a clone or with another spelling keeps the
merge-base rejection. A class with or inherited sharing
keeps the merge-base path.

## Where the rules run

| Branch suffix | Responsibility |
| --- | --- |
| describe | Merge reference facets when building the saved field descriptor. |
| provenance | Preserve project field ownership when recording the pre-overlay schema. |
| defaults | Track the source of constructor values and check access in denial order. |
| inventory | Give ordinary SOQL a private view of stock parents. |
| outbound | Resolve the empty query-only view before SQL execution. |
| request | Resolve a writable self-reference through assignment, insertion and dynamic query. |
| resource | Resolve an assignment input before validating the resource. |
| comments | Validate editor assignment on partial comment insert. |
| letterhead | Check the content of a loaded letterhead at insert. |
| metrics | Validate access to a missing metric relationship. |
| queue | Reject an attempt to schedule a test from a test. |
| territory | Resolve and check the active flag of the referenced territory. |
| capacity | Validate availability of the feature at insert. |

The defaults branch includes the provenance change so it can be tested on
its own. The inventory and comments branches share the same record-feed
projection. The comments branch owns the explicit editor check. The defaults
projection. The comments branch owns the explicit editor check and the
loaded-comment rejection, keyed on its own constructor marker. The defaults
branch owns the earlier field access check on loaded rows.

The saved field inventory supplies the assigned reference type and its
version interval. The input is separate from a queryable column.

    NATIVE request-input N/saved_standard_field_inventory/details/org.tsv:44 saved 65-68
    NATIVE resource-input N/saved_standard_field_inventory/details/org.tsv:137 saved 66-68
    NATIVE capacity-input N/saved_standard_field_inventory/details/org.tsv:180 saved 55-68

## Boundaries

The six probes in N/saved_metric_insert/org.tsv:2-15 failed to compile.
None observed DML. Preserve ordinary validation for supplied references,
explicit nulls, mixed lists, blank or cloned records, typed lists, helpers
running with sharing and calls through a different source API. The
controls in N/saved_metric_insert/cases.tsv record local results only.
Records cleared without a prior write, a cleared OrgMetric, a write after
clear(), and lists mixing cleared and untouched rows keep ordinary
validation. So do cleared rows at other APIs, with sharing, or in
anonymous Apex, Map.deepClone() copies of cleared rows, and lists mixing a
List.deepClone() copy with an original. No row covers any other deep copy:
a non-null or typed write before clear(), two copied rows, deepClone with
options, a copy of a copy, or List.clone() of the copy. These keep the
merge-base REQUIRED_FIELD_MISSING until a capture shows otherwise. No row shows whether catch
(Exception) catches the deep-clone UnexpectedException. Glade keeps that
exception uncatchable, as it does by default.

The saved request submissions in N/saved_request_lookup/org.tsv:2-22
failed to compile at the first token. They establish no runtime result.
The local controls keep the earlier behavior for string inputs, constructor
reads and inserts, mixed-version calls, field expansion and direct lookup
filters. Inline SOQL, declared fields, complete schema snapshots and insert
automation retain their ordinary paths.

The sweep helper and sweep-setup table are excluded. Keep the base behavior
for the deferred FeedComment batch and Event batch without duration.
Anonymous controls do not extend saved assignments to dynamic reads.
The conflicting messaging, shipment and swarm outcomes and opaque platform
faults provide no additional rule. The setup traces report status codes.
They do not establish additional error text, record counts as conditions,
syntax requirements, source identities or project layouts.

# Loaded WorkOrder insert

Each observation below comes from a plain Developer scratch org with an
empty namespace. The sources are synthetic saved `@IsTest` classes, one
trigger and anonymous blocks. The rows do not cover flows, batch or
schedulable jobs, managed packages, other profiles, `runAs` of a different
user, or a trigger inside `runAs`.

N means `internal/apextest/testdata/conformance/historical_lookup_debug/workorder-parent`.

## Rule

`newSObject(null, true)` loads `IsGeneratedFromMaintenancePlan = false`,
`StatusCategory = 'None'` and `IsClosed = false` on a WorkOrder. An insert
of that row fails with `CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY` on those
three fields, in that order, when all of these conditions hold:

1. The insert runs in a saved `@IsTest` in a plain Developer org. Anonymous
   Apex accepts the row at 66, 67 and 68.
2. The row was loaded with defaults, by a dynamic or a typed token, and the
   three fields were not assigned. `new WorkOrder()` and
   `newSObject(null, false)` are accepted. Setting another field, even to
   null, does not matter.
3. Either the insert is in explicit `USER_MODE`, at any API from 50 to 68,
   or it is a default-mode insert (statement, `Database.insert(row)`,
   `Database.insert(rows)` or `Database.insert(rows, false)`) and the class
   or trigger that runs the insert is saved at 67 or 68. On a synchronous
   path the API of the `@IsTest` class that entered the run does not
   matter: a helper saved at 68 rejects under tests saved at 50, 60, 66, 67
   and 68, and a helper saved at 50, 60 or 66 accepts under tests saved at
   67 and 68, also in a mixed statement and a mixed partial insert. Under
   tests saved at 60 and 66, a helper saved at 68 also rejects
   `Database.insert(row)` and each WorkOrder row of a partial insert, and
   saves an Account in the same partial list. A
   trigger saved at 68 rejects under every test API from 50 to 68, and a
   trigger saved at 60 accepts. A class saved at 67 or 68 rejects also when
   a helper saved at 60 calls it. `SYSTEM_MODE` (`insert as system`,
   `AccessLevel.SYSTEM_MODE`) never rejects.

A statement reports index 0. A partial insert reports the error on every
row. The result does not depend on the row count (1, 2, 3), on the helper's
sharing keyword (none, `with sharing`, `without sharing`), or on the origin:
a trigger, `@TestSetup`, an `@future` method, a Queueable, and
`System.runAs` of the running user all reject when the code that runs the
insert is saved at 67 or 68 and the test is saved at the same API. An
`@future` method and a Queueable saved at 60 accept under tests saved at 50
to 68.

The matrix capture ran in phase mode and did not confirm its relay helpers'
saved APIs; its `relayTo60` entries reject. The relay and cross captures
saved their helpers, jobs and triggers through the tooling API and listed
their APIs, so their rows decide the cells that cross APIs.

    NATIVE loaded-fields-by-mode N/constructor-fields.tsv:2-70 istest 50.0-68.0
    NATIVE setup-parent-rejected N/org.tsv:2-11 istest 50.0-68.0
    NATIVE setup-parent-rejected N/secure-default.tsv:2-5 istest 67.0-68.0
    NATIVE secure-code-matrix N/matrix/org.tsv:2-3 istest 67.0,68.0
    NATIVE legacy-code-matrix N/matrix/org.tsv:4-5 istest 60.0,66.0
    NATIVE anonymous-accepts N/matrix/org.tsv:6-8 anonymous 66.0,67.0,68.0
    NATIVE origin-and-shape N/origin/org.tsv:2-3 istest 67.0,68.0
    NATIVE older-code-accepts N/relay/org.tsv:10-11 istest 67.0,68.0
    NATIVE relay-saved-apis N/relay/org.tsv:6-9 tooling 67.0,68.0
    NATIVE inserting-code-api N/cross/org.tsv:12-14 istest 60.0,67.0,68.0
    NATIVE inserting-code-api N/cross-low/org.tsv:10-11 istest 50.0,66.0
    NATIVE cross-saved-apis N/cross/org.tsv:6-11 tooling 60.0,67.0,68.0
    NATIVE cross-saved-apis N/cross-low/org.tsv:6-9 tooling 50.0,66.0
    NATIVE database-insert-shapes N/shapes/org.tsv:6-7 istest 60.0,66.0
    NATIVE shapes-saved-apis N/shapes/org.tsv:4-5 tooling 60.0,66.0
    NATIVE setup-same-api N/setup/org.tsv:2-5 istest 50.0,60.0,66.0,67.0

In the lookup sweep this stops every probe whose setup needs a WorkOrder
parent at 67 and 68: Expense, TimeSheetEntry, ProductRequest,
ProductRequestLineItem and WorkPlan through `WorkOrderId` or
`WorkOrderLineItemId`.

## Glade model

`internal/vm/standard_insert_defaults.go` lists the three WorkOrder fields,
with access checks from API 50. The loaded-default route marks them on
`newSObject(null, true)`. Explicit user mode checks them in the user-mode
insert check, as before.

`codeKeyedInsertDefaults` sends every default-mode WorkOrder insert to
`codeKeyedInsertDefaultFields`, whatever data mode the inserting code
resolves to. In a test run it rejects the marked fields when the code that
runs the insert is saved at 67 or later. For an `@future` or Queueable job
the entry test class must also be saved at 67 or later, as in the origin
rows. In a `@TestSetup` method the entry test class must also be saved at
67 or later: the setup rows ran code saved at the test API (accepts at 50,
60 and 66, rejects at 67, `setup/org.tsv:2-5`) and a helper saved at 60.
The statement path and the `Database.insert` path without an
`AccessLevel` or `DMLOptions` argument call it.

The plain saved-test inventory does not load defaults under `runAs`, in
async jobs or in a trigger body. `codeKeyedLoadsInsertDefaults` loads the
three WorkOrder fields there when the code that builds the row is saved at
67 or later: in `runAs` of the running user, in an `@future` or Queueable
job, and in a trigger body fired outside both. The native errors name the
three fields in those contexts.

## Kept at merge-base behavior

No row covers these. Each is pinned by a test in
`internal/apextest/saved_workorder_parent_test.go`.

- An `@future` or Queueable job class saved at 68 under a test saved at
  60: accepts (`TestSavedWorkOrderParentUncapturedBoundaries`). The async
  rows at 67 and 68 ran under a test saved at the job's API.
- A trigger saved at 68 fired inside `System.runAs`: accepts
  (`TestSavedWorkOrderParentUncapturedBoundaries`, `triggerRunAs`).
- `System.runAs` of another user: accepts through a helper saved at 60
  (`TestSavedWorkOrderParentUncapturedBoundaries`).
- Anonymous Apex calling a class saved at 68: accepts
  (`TestAnonymousWorkOrderParentSavedCallee`).
- A helper or trigger saved at 68 called from `@TestSetup` of a test saved
  before 67: accepts (`TestSavedWorkOrderParentSetupUncaptured`). The setup
  rows saved all code at the test API.
- Batch, schedulable, flow and event-subscriber origins, and
  `Database.insert` with `DMLOptions`: no entry check.

The rows show the test entry API is irrelevant for a helper relay, the
`Database.insert` shapes, a runAs of the running user and a trigger in a
test method. Glade applies that only to test-method code, not to
`@TestSetup`.

A mixed partial list of a loaded WorkOrder and an Account inserted by code
saved at 68 fails the WorkOrder row and saves the Account. The shapes rows
show this for a helper under tests saved at 60 and 66; the test class's own
insert at 68 follows the same rule (`TestSavedWorkOrderParentUncapturedBoundaries`,
`mixedPartial`). If the inserting code resolves to user mode, the user-mode
check keeps every row.

Other objects in the same defaults table keep their current API rule. No
row here covers them. Before API 67 several TimeSheetEntry and WorkPlan
probes differ for other setup parents. Those are separate behaviors.

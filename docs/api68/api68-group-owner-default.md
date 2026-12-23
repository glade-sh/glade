# Loaded Group owner denied on saved default-mode insert

Capture paths are relative to `internal/apextest/testdata/conformance/`.

## Rule

An `insert` statement throws `System.DmlException` when all of these hold:

1. The statement is a plain `insert` in default access mode. `insert as
   system`, `insert as user` and `Database.insert` are out of scope.
2. The executing source API is 67.0 or 68.0.
3. The code runs in an Apex test, in a saved class (a test class or a
   non-test helper, with or without sharing). It is not in a trigger, in code
   a trigger reached, or in async code.
4. The test runs outside `System.runAs`, or inside one `System.runAs` of the
   running test user.
5. Every row in the statement is a `Group` built with
   `newSObject(null, true)`. Its `OwnerId` and `Type` are the loaded values,
   not values the code set.
6. Glade's describe reports `Group.OwnerId` as not createable.

The exception message is
`Operation failed due to fields being inaccessible on Sobject Group, check errors on Exception or Result! `.
Row 0 has status `CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY`, field names
`OwnerId`, and the message ending `  fieldNames: OwnerId`. No Group is
created.

- NATIVE loaded-two-rows group_owner_default/org.tsv:2-5 istest 62,66,67,68
- NATIVE loaded-one-row group_owner_default/org.tsv:6-9 istest 62,66,67,68
- NATIVE insert-as-system group_owner_default/org.tsv:10-13 istest 62,66,67,68
- NATIVE no-loaded-defaults group_owner_default/org.tsv:14-17 istest 62,66,67,68
- NATIVE typed-constructor group_owner_default/org.tsv:18-21 istest 62,66,67,68
- NATIVE non-test-helper-relay group_owner_default/org.tsv:22-25 istest 62,66,67,68
- NATIVE with-sharing-helper group_owner_default/org.tsv:26-29 istest 62,66,67,68
- NATIVE runAs-self group_owner_default/org.tsv:30-33 istest 62,66,67,68
- NATIVE loaded-values group_owner_default/org.tsv:34-37 istest 62,66,67,68
- NATIVE anonymous-insert group_owner_default/org.tsv:38-41 anonymous 62,66,67,68
- NATIVE group-parent-lookup-setup historical_lookup_debug/group-parent.tsv:2-25 istest 50-68
- NATIVE group-queue-target-lookup-setup historical_lookup_debug/group-queue-target.tsv:2 istest 50-66

The lookup sweep rows place the API boundary. Every API from 50.0 through
66.0 creates the Group parent. 67.0 and 68.0 fail.

## Left at merge-base behavior

No native row covers these cells, so the insert still succeeds.
`TestGroupOwnerDefaultUncapturedCells` pins each one at 67.0 and 68.0:

- `System.runAs` of a different user
- two nested `System.runAs` blocks of the running test user
- a helper reached from an `after insert` trigger
- a helper reached from a `@future` method
- an explicit `OwnerId` over the loaded one
- an explicit `Type = 'Queue'` over the loaded `Regular`
- a list that mixes a typed `Group` and a loaded one
- `Database.insert`
- anonymous Apex that calls a saved non-test helper

Flow-origin inserts, other async kinds and APIs above 68.0 are not covered
by rows or pins. The code keeps them at merge-base behavior.

## Where it applies

`executeDML` (`internal/vm/dml_runtime.go`) checks the rule for default-mode
inserts. It calls `savedGroupOwnerDefaultScope` for conditions 2-4 and
`enforceLoadedGroupOwnerDefault` for conditions 5-6. Both are in
`internal/vm/permissions_runtime.go`. The check runs in the shared VM that
the `@IsTest` runner uses. The tests replay it through `apextest.Run`.
Anonymous Apex is outside condition 3.

## Known differences

- Native `newSObject(null, true)` on Group also loads
  `DoesIncludeBosses=false` and `DoesSendEmailToMembers=false`. Glade loads
  only `OwnerId` and `Type` (org.tsv:34-37). The replay checks the values
  Glade loads and requires `OwnerId` and `Type` among them.
- After the create fails, the sweep helper queries existing Group rows. The
  native TargetQueueId run used a different scratch org that already held two
  Groups (`group-queue-target.tsv:3`). That count is org data, so the 67.0
  and 68.0 trace is not replayed.

## Tests

- `TestGroupOwnerDefaultNative` replays the 40 rows.
- `TestGroupOwnerDefaultUncapturedCells` pins the merge-base cells.
- `TestSavedGroupParentLookupNative` and
  `TestSavedGroupQueueTargetLookupNative` replay the sweep traces.

ABI: no constant changed. The release cut should treat this as a
semantic-behavior bump (`SemanticABI`), because cached test results at 67.0
and 68.0 change.

# AccountContactRelation after insert

Captured on 2026-11-30 from 07:00 to 07:10 UTC in a fresh Developer scratch org.
The first fixture set only accountSettings.enableRelateContactToMultipleAccounts.
The deployment failed with Invalid type: AccountContactRelation. The successful
fixture added ContactsToMultipleAccounts to features. The scratch definition,
Apex probes and org.tsv are under
`internal/apextest/testdata/conformance/account_contact_relation_insert/`.

At each of APIs 62.0, 67.0 and 68.0, set the handler and trigger metadata to
the same version as the request. Deploy RelationAccountMarker and
MarkRelationAccount with `sf project deploy start` and execute
`sf apex run --api-version VERSION -f probe.apex`. Query the relationships and
all three accounts separately after each insert. The unrelated account and
the pre-insert descriptions control for an update to the wrong account.
The savepoint is rolled back after each observation.

For the bulk and rollback controls, also deploy ObserveContact, ObserveRelation,
RejectRelation and RelationAccountTest. Run timing.apex and partial.apex by the
same anonymous route. Run `sf apex run test --tests RelationAccountTest.observe
--synchronous` at each version. One test ran and passed each time.

On the pinned build the anonymous probe returned zero direct rows and left Parent
at parent-initial. The explicit insert produced one indirect row and set Linked
to indirect. The duplicate insert succeeded. Native observations are in org.tsv.

The insert side of Contact upsert was captured with upsert.apex at all three
versions. Both scratch fixtures were deleted after use.

## Review follow-up

Captured on 2026-11-30 in a new Developer scratch org with the same
ContactsToMultipleAccounts shape and default relationship retention settings.
The scratch org was deleted after capture. Anonymous and named Apex agreed at
APIs 62.0, 67.0, and 68.0. The follow-up source is in
`review_project` and the observations are in `org.tsv`.

The limits probe ran without relationship triggers and reached statement 150
with one additional DML row and one generated relationship. The validation
probe added the rule in `review_validation` and confirmed that a primary
relationship passes while an explicit indirect relationship without Roles
fails. The exception probe reported one failure at Contact index 1 with a
null DML ID and rolled back both Contacts.

On reassignment the former row retained its identity and became indirect.
An existing relationship to the destination Account was promoted in place.
An API 68.0 control confirmed that promotion preserves an inactive row's
IsActive value and EndDate. Clearing the only direct relationship fired
relationship delete triggers. Clearing the primary Account while indirect
relationships remained failed with CANNOT_REPARENT_RECORD. Relationship
trigger phases observed the updated Contact before its after-update trigger.

## Generated relationship primary pair

A fresh Developer scratch org with Contacts to Multiple Accounts rejected two
before-insert trigger mutations on a generated direct relationship. The trigger
either assigned a different Account to the relationship or moved the related
Contact to that Account in a nested update. Anonymous Apex at APIs 62.0, 67.0,
and 68.0 returned UNKNOWN_EXCEPTION with the message
`expected indirect AccountContactRelation`. Both failures rolled back the
Contact and its relationships. The control saved one direct relationship to the
Contact's primary Account. The same assertions on status and stored rows passed
in named Apex at each version. The source is in `direct_project` and
`direct.apex`. The scratch org was deleted after capture.

## Local verification

Go 1.27.4 with CGO enabled. The API 62.0 anonymous regression failed on
the test commit before the runtime fix. All 15 anonymous and named subtests
passed after the fix. The new DML, runner and server tests also passed when
rerun from a clean Git archive.

| Command | Result |
| --- | --- |
| `gofmt -l` on the seven changed Go files | Clean |
| `go build -p 2 ./...` | Passed |
| `go vet -p 2 ./...` | Passed |
| `go test -p 2 ./internal/dml -run '^TestInsertDirectContactRelation$' -count=1` | Passed |
| `go test -p 2 ./internal/apextest -run '^TestAccountContactRelationInsertNativeRoutes$' -count=1` | Passed |
| `go test -p 2 ./internal/server -run '^TestAccountContactRelationToolingExecuteAnonymous$' -count=1` | Passed |
| `go test -p 2 -timeout=0 ./internal/vm -run '^(TestOrgAccountContactAvailabilityNativeVMRoutes\|TestOrgAccountContactAvailabilityNativeRecordHosts\|TestExecAfterTriggerAddErrorProducesPartialDMLResults\|TestNeedsEarlyDMLRollbackSnapshotSkipsSinglePlainInsert\|TestNeedsEarlyDMLRollbackSnapshotKeepsRiskyCases)$' -count=1` | Passed |

The repository public-release guard reports four mailbox findings in the
existing third-party notices and license files. Running TestPublicReleaseData
on the pinned commit reproduced the same four findings. The capture-notes
location passes TestNoCampaignTextInSourceAndTestdata. The readiness checker
also flags the runtime cache ABI bump assigned to release integration.
The local leak scan passed its pattern checks with the private denylist unset.

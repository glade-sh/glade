# Bulk child selection on the named Apex test route

On 2026-11-30, each test method inserted one Account and constructed ten Contacts
under that Account. A set of synthetic last names controlled eligibility. Each
method passed the selected list to `Database.insert(selected, false)` and
queried both the count and the last names of Contacts by the new Account Id.

The Developer Edition scratch org used its defaults with no additional features,
settings, permission sets or automation deployed. Only the test class was
deployed. For each API in `cases.tsv`, both the project source API and class
metadata API were set to that version. The stored ApexClass.ApiVersion was
queried after deployment. Each method ran separately through
`sf apex run test --tests BulkChildSelectionTest.<method>` at the matching
API version.

All six native executions passed. The rows in `org.tsv` come from their test
debug logs. Each DML entry records the synthetic label, success flag and error
status codes in submission order. The final column records the UTC start of
the test invocation. Each readback used the same transaction as the insert.
After capture, the scratch org was deleted and its Dev Hub had zero matching
active scratch orgs.

The Glade runner at `e15f33b0d4587649bac58b319829bd2ef8fb708f` matched
every recorded DML result, count and label at all three APIs. With ten eligible
labels the parent query returned ten children. With only Row 2 and Row 8
eligible the query returned those two children. Neither control had a DML
failure.

[Case table](../../../internal/apextest/testdata/conformance/bulk_child_selection/cases.tsv) · [Native rows](../../../internal/apextest/testdata/conformance/bulk_child_selection/org.tsv)

## Outstanding configured-route capture

The two-eligible control admits Row 2 and Row 8 by construction. To determine
where the reported route reduces ten children to two, the remaining capture
requires the named entry point and a synthetic equivalent of its active
eligibility configuration. Record the source API, enabled feature or setting,
selector rule and inputs, and any required permissions or automation. Keep that
configuration active and pass all ten synthetic candidates through the entry
point. Record the candidate count before selection, the selected count and
labels, every partial-insert result and error status, and the count and labels
read back by parent Id at the reported transaction boundary. Compare that run
to these controls at the same API.

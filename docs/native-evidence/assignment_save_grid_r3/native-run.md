# Round 3 assignment-save probe setup

Bucket `416f09f391` reports 3,002 differing pairs on APIs 50–68.
[`samples.tsv`](samples.tsv) identifies the 18 sampled probe/API pairs, their join lines, and
the corresponding methods in the original conformance projects.

The fast-grid input bundle at `5e7b784dda71579b7352d8def6bc0c7f79e1c78f`
contains the manifest `tier2-priority-20261124.jsonl`. The sample projects use
the default scratch shape. Each declares the Apex classes, queue, and
triggers. Those files match the corresponding conformance projects byte
for byte. The manifest omits both files below from every sample's dependencies.

- `force-app/main/default/assignmentRules/Case.assignmentRules-meta.xml`
- `force-app/main/default/assignmentRules/Lead.assignmentRules-meta.xml`

The original fixtures deploy an active rule for each object that assigns
matching records to `AssignmentSaveQueue`. The probes count queue owners and
record before/after update events. Their trigger rejections depend on an
observed owner change, which determines whether the probe exercises the
rejected assignment, rollback, and survivor retry. Controller follow-up
probes request the same default assignment on a subsequent Database update.

The manifest contains 178 methods across these four fixtures. Its 12
controller-only saves, four disabled-header cases, and four explicit
unknown-ID cases leave 158 methods. Across 19 APIs that yields the
reported 3,002 pairs. The private membership file is needed to verify
that mapping.

[`org.tsv`](org.tsv) preserves the 32 Salesforce control rows for the 16 distinct sampled
methods, captured at API 62 and 67 with the original metadata and named-test
route. Each row comes from its fixture's `api{62,67}/istest/org.tsv`, with
source and payload checksums recorded in the adjacent `RUN-FACTS.txt`.
For every sampled method, the payload is identical at the two captured APIs.

## Base replay

Each sampled method was executed at its recorded API on integration base
`ba6e1492699579bccd1c96fa79e7cd5debc53094`. The first run used the grid
dependency set. All 18 payloads differed from the active-rule controls.
The second run added the two metadata files. All 18 payloads matched
their corresponding API 62 and 67 controls. The final column in
[`samples.tsv`](samples.tsv) lists the payload fields that changed between the two local
runs. These are local observations at the sampled APIs.

At API 67, `Lead_update_userstatement_after_atomic` without the rule
produced four trigger events with zero owner changes and no exception.
With the rule restored, it produced an owner-changing pass, retried two
survivors, and returned the native `FIELD_CUSTOM_VALIDATION_EXCEPTION`
at index 1.

## Disposition

The grid input omission makes the sampled assignment behavior dependent on
scratch-org state. The private grid join and the sampled native messages
were unavailable on the cloud worker. The checked-in controls establish
behavior with the active rule present. A native replay that verifies the
active rule and queue is needed before attributing the remaining grid
differences to a runtime defect. A separate native control with a verified
absence of an active default rule would be needed to decide that case. The
original edge-route controls show that an explicit unknown rule ID can
still produce update-trigger events with zero owner changes.

## Existing conformance tests

- `TestAssignmentSaveNativeConformanceAPIRoutes` and
  `TestAssignmentSaveNativeConformanceAPIRoutes67` cover list DML, per-record
  options, atomic and partial rollback, and trigger chunking.
- `TestAssignmentSaveScalarAndFilteredNativeConformanceAPIRoutes` covers
  scalar saves, filtered batches, varied headers, and retry limits.
- `TestAssignmentSaveUserModeNativeConformanceAPIRoutes` covers the explicit
  DML and Database user-mode routes.
- `TestAssignmentSaveStandardControllerNativeConformanceAPIRoutes` covers
  controller saves and follow-up assignment.

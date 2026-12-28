# Reading roll-up totals during a save

`internal/dml/summary_batch.go` makes the publication decision in
`canStageSummaries`. Only terminal, declared totals can wait. If a parent
is itself a child of any roll-up, the whole batch publishes each change
through `PutRecord` before computing the next relation. This includes
relations through a different field or lookup. A fresh engine can read
the lower row straight from storage.

The batch also publishes each row for child formulas, lookup filters,
validation, duplicate rules, automation and change observers. Nested saves
and rollback points flush first. A save flushes before returning to its
caller. The flush overlays just the changed fields on the latest stored
parent. In particular, clearing or restoring a lookup between two child
writes survives the flush.

## Parent writes

Insert and undelete in `dml.go`, update and delete in
`mutation_update_delete.go` and cascade restore in `delete_relationships.go`
call `rollUp`. It enters `recalculateSummaries`, as do
`recalculateSummariesAbove` for ancestors and
`recalculateSummaryFieldsForChildren` for `RowsTakenBack` and
`UndoSummaryUpdate`.

The v0.5.4 parent write in `summary.go` runs `applyQuoteDerivedFields`
then `PutRecord`. Both eager writes and the flush use `storeSummaryParent`
for those steps. This normalizes Subtotal and TotalPrice, defaults
LineItemCount and derives GrandTotal and Discount. The flush also refreshes
the queued after image. Isolation journal entries, changed fields and
trigger causes stay at the individual changes.

This write has no separate expected revenue, line price, field history,
change event or system stamp step. Normal row saves keep their own
derivations and observers. Parent validation, triggers and automation
still run in `summaryParentRun.save` after publication.

## Membership

A table with no index uses an eight-byte write clock. One bit tells the
writer whether to maintain child indexes. The records map owns the
lifetime of the optional metadata, so retaining a token keeps only the
clock. A fresh reader checks the foreign keys against the index, including
rows that moved into a previously empty group through a shared field map.
This check scans the keys. Within a save, the calculation keeps the
validated index while its own writes account for every clock step.
Several summary fields on the same parent can advance the clock several
times for one before and after pair. A different table or an unexplained
write discards the saved index and accumulators.

## Readers

These are the entry points for live values and for deliberate snapshots.
The snapshots implement trigger timing independently of write batching.

| Package and file | Read path | Source |
| --- | --- | --- |
| dml/summary.go | `rollUp`, `RowsTakenBack` and `UndoSummaryUpdate` reach `recalculateSummaries` | `summaryBatch.overlay` supplies prior totals for the parent being changed. `recalculateSummariesAbove` only runs over published lower rows. |
| dml/summary_calculation.go | `evaluate`, `recount`, `contribution` and `change` | Live child rows by foreign key. Untracked maps use a full recount. Amounts and filters use `summaryAmount.of` and `summaryRecordFieldValue`. |
| dml/summary.go | `BeginSummaryHold`, `carrySummaryDeltaOut` and `LandSummaryHold` | The first two use `evaluateSummaryFieldBatch`. Upsert landing reads saved rows and adjusts frozen values between groups. |
| dml/summary.go and dml.go | `PeekSummaryUpdates`, `TakeSummaryUpdates`, `settleSummaryUpdates`, `OwnSummaryUpdates`, `BusySummaryRows` and `SummaryLanding` | Before and after images, published parents and deliberate holds during parent validation, refusal, retry and trigger execution. |
| dml/formula.go | `valueForRecordField` and `formulaRelationshipFieldValue` | Both can construct a fresh engine. `evaluateSummaryField` checks holds then recounts live children. Supplied trigger fields retain their snapshot. |
| soql/soql.go | `projectRecord` and `recordValue` for projections, relationship paths, filters, ordering and aggregates | `calculatedFieldValue` → `resolvedCalculatedFieldValue` → `calculatedSummaryFieldValue` → DML `EvaluateRecordSummaryValueInOrg`. Formula projections call the DML formula evaluator. |
| soql/literal_field_binding.go and scan_record_field.go | `literalRecord.read` and `scanRecordField.value` | Bound literals call `resolvedCalculatedFieldValue`. `prepareScanRecordField` excludes summaries and formulas from raw field reads, so scans use `recordValue`. |
| vm/lookup_assign.go and platform_sobject_members.go | `lookupPathFromHop` from interpreted and bound expressions, `missingSObjectFieldValue` from property reads, dynamic `get` and generated field access | Explicit and projected fields keep their values. Live COUNT and SUM reads use VM `evaluateSummaryField`, including `summaryFiltersMatch` and `summaryRecordFieldValue` on published children. |
| vm/platform_sobject_members.go | `formulaRecordFromSObject`, `addTriggerSnapshotFields` | A live row fills missing fields. Trigger formulas take their supplied summary and reference fields. |
| vm/dml_runtime.go and summary_parents.go | `applyDMLWithAccessPolicy`, `applyUpsertDML`, `saveUpsertRows`, `runSummaryUpdateTriggers` and `summaryParentRun.refresh` | The engine save has returned before parent reads. Trigger.old, Trigger.new and queries during landing obey the hold. Ordinary saves preserve read-only calculated fields. |

## Checks

`TestSummaryBatchWork` checks one terminal write. `TestSummaryBatchObserver`
and `TestSummaryBatchNestedSave` check publication between rows.
`TestSummaryDeletePreservesLookupHistory` checks the stored row, queued
update and undelete. `TestSummaryBatchUpperFormula` and
`TestSummaryBatchUpperSelfLookup` check the two upper totals.
`TestSummarySaveObservations` compares the SOQL and trigger traces of
indexed and untracked tables. `TestSummaryQueryCatchesFaultsAfterRollback`
checks that queries detect a missing lookup and stale formula input,
then recover after a lookup is restored behind the index.

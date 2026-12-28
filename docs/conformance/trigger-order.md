# Trigger row order

The unit of work is the save batch that Glade 0.5.3 formed. A plain update
or delete keeps the caller's positions through validation, storage, roll-ups,
retries, change events and result assembly. A validation failure in an
atomic mixed batch stops the save before after-triggers can publish events.
For a single object, the other rows can still finish before rollback.

Within each existing Apex trigger batch, order positions by the case-sensitive
Id identity. Gather old and new records together and build the maps in list
order. Put edits and errors back at the original positions before merging
results. An insert, undelete or upsert keeps its existing dispatch.

Only the Apex trigger lists use this order. Deferred automation keeps the
0.5.3 save order. On the ordinary update path, Glade finishes each record's
workflow, after-save Flows and trigger refire before moving to the next
record. A Process Builder cohort keeps its existing phases.

## Next steps

- To match the [Flow inserts](../../internal/apextest/testdata/conformance/dml_row_order/org.tsv#L7),
  make one ordered pass over all automation per record. Keep the original
  positions and object boundaries through failures and retries. Running
  Flows separately lets a later workflow claim an earlier record's unique
  value, exposes later changes to a trigger and can run a Flow twice after
  a nested update. The `LogBI` entries in
  [the open gaps](../../internal/apextest/testdata/conformance/dml_row_order/gaps.tsv)
  show the order Glade produces today.
- Give each run of one type its own before, after and Flow cycle. See
  [the mixed-list capture](../../internal/apextest/testdata/conformance/dml_row_order/org.tsv#L50).
  Glade still groups a type's rows within each trigger phase. Separate cycles
  need a shared statement context for unique keys, final roll-up totals,
  batch-wide refusals and cascade indexes. They also need rollback of queued
  events when a later run fails.
  The [child and parent deletes](../../internal/apextest/testdata/conformance/parents_and_totals_rows/gaps.tsv)
  show the same boundary. A detail deleted before its master still gets its
  roll-up and any refusal. The trigger calls for the two deletes overlap,
  and a partial retry can run the master's triggers again.

  A trial of one save per run failed two controls in
  `TestTriggerOrderSaveBatch`: an after-commit event published by an earlier
  run was delivered after a later run rolled the statement back, and a
  work order line refusal that covers the whole batch no longer did.

`TestTriggerOrderSaveBatch` protects the shared save outcomes, and
`TestTriggerRowOrderNative` checks each captured answer or its exact entry in
`gaps.tsv` in the interpreter and the bound runtime.

# Case saves with no deployed default assignment rule

The named Apex tests requested the default assignment rule on Case inserts and
updates. Salesforce kept the original owners. Inserts in the update-only
trigger fixture produced no update events, including both 401-row batches.
Updates fired the original before and after triggers. A partial update with
an outer rejection also fired those triggers on the surviving rows.

## Salesforce observations

The table below identifies the archived Salesforce results at revision
`5c5dde830e4d1d12ff5f9bb42af1484f826b1e01`. Each range contains one
native row per API from 50.0 through 68.0, in ascending order. Chunk paths
are relative to `grid-retriage-int6/chunks`. The complete assertion messages
and exception types are preserved in
`internal/apextest/testdata/conformance/assignment_save_no_default/org.tsv`.
Each named test deliberately fails its final assertion to report the observation.

| Fixture | Test method | Chunk | Lines |
| --- | --- | --- | --- |
| assignment_save_edge_routes | Case_update_options_outerpostbefore_partial | chunk-03.jsonl | 4601–4619 |
| assignment_save_edge_routes | Case_update_scalar_before_partial | chunk-05.jsonl | 4865–4883 |
| assignment_save_routes | Case_insert_options_chunk | chunk-04.jsonl | 4505–4523 |
| assignment_save_routes | Case_insert_setoptions_chunk | chunk-04.jsonl | 3525–3543 |
| assignment_save_routes | Case_insert_scalar_before_atomic | chunk-04.jsonl | 5087–5105 |
| assignment_save_routes | Case_insert_statement_after_atomic | chunk-06.jsonl | 4905–4923 |
| assignment_save_routes | Case_update_statement_before_atomic | chunk-03.jsonl | 4811–4829 |

The corresponding manifests specify the default scratch shape and list the
observation class, probe class, queue and triggers. Their listed sources match
the repository fixture files byte for byte. Both assignment-rule metadata
files are absent from the manifests. The scalar insert in this table uses
the update-only trigger fixture.

## Local replay

For each API, copy each fixture project, omit the two assignment-rule metadata
files and set the project, class and trigger metadata versions to that API.
Run `glade test --project <copy> --class AssignmentSaveObservationTest --method <method> --json`.
Compare the failed method, exception type and complete assertion message with
the Salesforce row for the same method and API. The original fixtures retain
their deployed active rules and their independent API 62.0 and 67.0 controls.

## Independent Salesforce replay

On 2026-12-02 a fresh Developer scratch org had zero active Case assignment
rules. For each API from 50.0 through 68.0, a validation deployment compiled
each fixture's queue, triggers, probe class and selected named test methods
at that version. The tests ran with both assignment rule files omitted.

For the two 401-record assertions, extra test methods reported successive
450-character slices of the same probe result in separate transactions.
The reported total lengths and original assertion prefixes agreed with the
reassembled JSON. All 133 complete payloads matched the archived rows.
The Dev Hub confirmed deletion of both scratch orgs created during capture.

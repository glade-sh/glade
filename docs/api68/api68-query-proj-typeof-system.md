# System-mode Task TYPEOF queries

Capture paths are relative to `internal/apextest/testdata/conformance/`.
The original `query_projection_typeof` capture contains 283 rows including
its controls. The `query_projection_typeof_maps` capture has 18 additional
saved-test results and the Apex assertions that produced them.
The `query_projection_typeof_probes` capture has 18 more at the same APIs.
All three captures use isolated tests without a trigger or a runAs block.

## T1. Populated-field order

At APIs 50–68 the saved tests use `Database.query(String)` or
`Database.queryWithBinds` with system access. The calling test classes
declare `without sharing`; at 62, 67 and 68 a `with sharing` class shows the
same order. Default access is covered through API 66.
The reader owns the Task and its Account. The query selects Id, optionally
formats one Task DateTime field, then projects What with one Account WHEN
branch and at most one unused ELSE field. The selected Account field has
Phone display type and a non-null value. The only filter compares the Task
Id with an Id, String or literal.

The Task populated map serializes as `What, WhatId, [formatted field], Id`.
The nested Account SObject serializes as `attributes, Id, Phone`. Serializing
the Account populated map separately gives `Phone, Id`. With no formatted
field, Apex iterates the Task keys as `Id, WhatId, What` and the Account
keys as `Id, Phone`.

- NATIVE order-baseline query_projection_typeof/org.tsv:40 istest 50.0
- NATIVE order-baseline query_projection_typeof/org.tsv:58 istest 68.0
- NATIVE order-String-bind query_projection_typeof/org.tsv:59 istest 50.0
- NATIVE order-literal query_projection_typeof/org.tsv:97 istest 50.0
- NATIVE order-scalar query_projection_typeof/org.tsv:116 istest 50.0
- NATIVE order-queryWithBinds query_projection_typeof/org.tsv:135 istest 50.0
- NATIVE order-alias query_projection_typeof/org.tsv:154 istest 50.0
- NATIVE order-default-mode query_projection_typeof/org.tsv:173 istest 50.0
- NATIVE order-default-mode query_projection_typeof/org.tsv:189 istest 66.0
- NATIVE order-ELSE-Id query_projection_typeof/org.tsv:190 istest 50.0
- NATIVE order-Fax query_projection_typeof/org.tsv:209 istest 50.0
- NATIVE order-FORMAT(LastModifiedDate) query_projection_typeof/org.tsv:228 istest 50.0
- NATIVE order-helper query_projection_typeof/org.tsv:266 istest 50.0

The additional tests at 62, 67 and 68 also check a Queueable drained by
`Test.stopTest()`, a custom Phone field, `FORMAT(SystemModstamp)` and a
write to Subject. The last test observes `Subject, What, WhatId, Id`.
The complete versioned citations appear in
`typeof_populated_maps_native_conformance_test.go`.

- NATIVE task-and-parent-keys query_projection_typeof_maps/org.tsv:4 istest 68.0
- NATIVE parent-map query_projection_typeof_maps/org.tsv:7 istest 68.0
- NATIVE queueable-map query_projection_typeof_maps/org.tsv:10 istest 68.0
- NATIVE custom-phone query_projection_typeof_maps/org.tsv:13 istest 68.0
- NATIVE formatted-system-stamp query_projection_typeof_maps/org.tsv:16 istest 68.0
- NATIVE map-after-write query_projection_typeof_maps/org.tsv:19 istest 68.0

The probe tests at 62, 67 and 68 iterate the Task keys as `Id, WhatId, What`
in a `with sharing` class and inside an `@future` method drained by
`Test.stopTest()`. The versioned citations appear in
`typeof_system_probe_native_conformance_test.go`.

- NATIVE with-sharing-keys query_projection_typeof_probes/org.tsv:13 istest 68.0
- NATIVE future-keys query_projection_typeof_probes/org.tsv:19 istest 68.0

## T2. Query validation

At APIs 50–68 the synchronous, isolated tests use explicit system access
on the Task projection above. Each captured assertion carries the type and
message of a query error. The record-bind case selects Id and TYPEOF.
The timezone case adds one FORMAT column. The same validation runs for
both dynamic query APIs. At 62, 67 and 68 the probe capture also shows
the record bind through `Database.queryWithBinds`, a record bind on a Task
with no What parent, and `FORMAT(convertTimezone(LastModifiedDate))`, each
through `queryWithBinds` or `Database.query`.

| Input | System.QueryException message |
| --- | --- |
| Task record bound to the Id equality predicate | `Invalid bind expression type of Task for column of type Id` |
| `FORMAT(convertTimezone(CreatedDate))` | `Invalid aggregate function: convertTimezone` |

- NATIVE reject-record-bind query_projection_typeof/org.tsv:78 istest 50.0
- NATIVE reject-record-bind query_projection_typeof/org.tsv:96 istest 68.0
- NATIVE reject-convertTimezone query_projection_typeof/org.tsv:247 istest 50.0
- NATIVE reject-convertTimezone query_projection_typeof/org.tsv:265 istest 68.0
- NATIVE reject-record-bind-map query_projection_typeof_probes/org.tsv:4 istest 68.0
- NATIVE reject-convertTimezone-map query_projection_typeof_probes/org.tsv:7 istest 68.0
- NATIVE reject-convertTimezone-modified query_projection_typeof_probes/org.tsv:10 istest 68.0
- NATIVE reject-record-bind-no-parent query_projection_typeof_probes/org.tsv:16 istest 68.0

## Boundaries

Inline SOQL, anonymous Apex, runAs, triggers, SeeAllData, APIs below 50,
default access at 67–68, list predicates, other field types and multiple
FORMAT columns retain the merge-base behavior. So does the direct
`Database.query(String, AccessLevel)` overload. Its capture reports only
a row count. The populated map on that row belongs to `queryWithBinds`.
Records owned by another user retain the merge-base order. Batch Apex and
Schedulable jobs retain it too: the async rows cover a Queueable and an
`@future` method only. Query errors are raised only in the synchronous test
method.

## Regression coverage

| Test in `internal/apextest` | What it checks |
| --- | --- |
| `TestSystemTypeofPopulatedMapsNativeConformance` | All six saved probes at all three captured APIs |
| `TestSystemTypeofProbesNativeConformance` | The six bind, timezone, sharing and `@future` probes at all three captured APIs |
| `TestSystemTypeofBatchAndScheduledKeepMergeBaseOrder` | Batch Apex and Schedulable keep the merge-base order at 62 and 68 |
| `TestSystemTypeofQueryRejections` | Both exception types and messages at all 19 APIs, plus a local bind-map check at 68 |
| `TestSystemTypeofNativeProjectionOrder` | T1 cases and the API, query, access, ownership and isolation boundaries |
| `TestSystemTypeofRunAsKeepsMergeBaseOrder`, `TestSystemTypeofAnonymousKeepsMergeBaseOrder`, `TestSystemTypeofTriggerKeepsMergeBaseOrder` | runAs, anonymous Apex and an after-insert Task trigger |
| `TestSystemTypeofSerializedAndKeySetOrder` | Serialization and key iteration on the same Task |
| `TestSystemTypeofPhoneMetadata` | A Phone field and a Text namesake in an extra package |
| `TestSavedStandardTypeofPopulatedOrder` | Saved `soql_identity_c14` and `soql_locale_c14` fixtures at 50, 62, 67 and 68 |

See the [original capture requests](api68-query-proj-typeof-system-capture-requests.tsv).

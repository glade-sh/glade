# API 68 query projections: serialized TYPEOF key order at 62.0, 67.0 and 68.0

Base: `campaign/rolling-050b`. Paths are relative to
`internal/apextest/testdata/conformance/`. This note extends rule T2 of
`api68-query-proj-typeof-min-access.md` to three API versions. It changes
no other condition of T2.

Citation format: `NATIVE <behavior> <path>/org.tsv:<line> <route> <api>`.
`istest` is a saved isolated Apex test.

## Observable

A saved test copies `getPopulatedFieldsAsMap()` of one Task TYPEOF row
into a map in keySet order and serializes it. Salesforce emits the nested
What object first:

| Record | `keySet()` | `JSON.serialize` keys |
| --- | --- | --- |
| Task | `Id, WhatId, What` | `What, WhatId, Id` |
| What | `Id, Note__c` | `Note__c, Id` |

Before this change Glade emitted `WhatId, What, Id` and `Id, Note__c` at
APIs 62.0, 67.0 and 68.0. T2 had excluded those APIs because the only
rows there (`c11sharing_typeof_custom/org.tsv:2-13`) list keys sorted.

## Rule

Glade orders the row as above when all T2 conditions hold:

- the reader has the Minimum Access profile and runs the query in
  `System.runAs` inside the `@IsTest` method itself (one call frame);
- the query is dynamic `Database.query` on Task with `WITH USER_MODE`,
  selects Id and one TYPEOF What branch with a plain Text custom field, and
  binds only `Id = :x` with `x` a local declared Id;
- the reader owns the Task and the target and can read `Task.WhatId`;
- the grant and sharing context is one of the captured shapes: a single
  direct grant with EditTask, private target and `without sharing` entry
  (APIs 50.0-68.0; a read-only parent field is the same shape), or one of
  the seven grant and sharing variants of T2 (APIs 61.0-63.0 and
  66.0-68.0).

The change: one API gate in `minimumAccessTypeofOrder` skipped 62.0, 67.0
and 68.0 for every shape. It now allows 50.0-68.0. The single-grant shape
gains 62.0, 67.0 and 68.0. The seven variants gain the same three APIs,
because their own API set (61.0-63.0, 66.0-68.0) is unchanged and already
named them. Each gained cell has a row below.

## Evidence

`query_projection_typeof_key_order` holds 30 saved-test rows captured on
2026-12-18. Each test asserts both keySet sequences and the serialized
string in Apex, so `observe=Pass` is the native value.

- NATIVE serialized-key-order query_projection_typeof_key_order/org.tsv:2 istest 50.0
- NATIVE serialized-key-order query_projection_typeof_key_order/org.tsv:3 istest 61.0
- NATIVE serialized-key-order query_projection_typeof_key_order/org.tsv:4 istest 62.0
- NATIVE serialized-key-order query_projection_typeof_key_order/org.tsv:5 istest 66.0
- NATIVE serialized-key-order query_projection_typeof_key_order/org.tsv:6 istest 67.0
- NATIVE serialized-key-order query_projection_typeof_key_order/org.tsv:7 istest 68.0
- NATIVE LunarMixedGroup query_projection_typeof_key_order/org.tsv:8-10 istest 62.0 67.0 68.0
- NATIVE LunarTwoGrants query_projection_typeof_key_order/org.tsv:11-13 istest 62.0 67.0 68.0
- NATIVE LunarNoEditTask query_projection_typeof_key_order/org.tsv:14-16 istest 62.0 67.0 68.0
- NATIVE LunarWithSharing query_projection_typeof_key_order/org.tsv:17-19 istest 62.0 67.0 68.0
- NATIVE LunarPublic query_projection_typeof_key_order/org.tsv:20-22 istest 62.0 67.0 68.0
- NATIVE LunarReadOnlyOrder query_projection_typeof_key_order/org.tsv:23-25 istest 62.0 67.0 68.0
- NATIVE LunarHollowGroup query_projection_typeof_key_order/org.tsv:26-28 istest 62.0 67.0 68.0
- NATIVE LunarPlainSecond query_projection_typeof_key_order/org.tsv:29-31 istest 62.0 67.0 68.0

The fast-grid replay of the c11 restricted `typeofAllowed` class pinned at
62.0, 67.0 and 68.0 shows the same order at every grid API from 50.0 to
68.0. Those rows are not committed; the rows above decide the rule.

## Kept at merge base

All T2 boundaries are unchanged. At API 68.0 a test pins each of: typed
SOQL, a String bind, `WITH SYSTEM_MODE`, a helper frame, `inherited
sharing`, Standard User, three direct grants and an Email field. The variants keep the
merge-base order at 50.0-60.0, 64.0 and 65.0, where no variant row exists.

## Regression coverage

| Test (`internal/apextest`) | Covers |
| --- | --- |
| `TestRestrictedTypeofKeyOrderNativeConformance` | All 30 rows |
| `TestRestrictedTypeofKeyOrderAPI68Boundaries` | Captured reader and eight uncaptured shapes at 68.0 |
| `TestSecurityQ5TypeofProjectionOrder` | Committed Q5 reader of the same shape at 50.0, 62.0, 67.0 and 68.0 |
| `TestRestrictedTypeofProjectionOrder` | c11 project at 62.0, 67.0 and 68.0 now ordered |
| `TestRestrictedTypeofAccessNativeConformance` | Local order of the five completion-only variants at all six APIs |
| `TestRestrictedTypeofGrantAPIBoundaries` | Variants at 60.0, 64.0 and 65.0 keep merge base |

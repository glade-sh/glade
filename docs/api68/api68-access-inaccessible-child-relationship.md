# API 68 access: inaccessible child relationship field map

Base: `campaign/rolling-050b`. Paths are relative to
`internal/apextest/testdata/conformance/`. Citation format:
`NATIVE <behavior> <path>/org.tsv:<line> <route> <api>`.

## Behavior

A restricted user's child relationship query fails with the
`QueryException` `Didn't understand relationship '<rel>' in FROM part of
query call`. Salesforce fills `getInaccessibleFields()` with
`{<child object>=[<child lookup>]}`. Before the landed child-lookup rules,
Glade raised the same message with `{}` at APIs 50–61 and 68.

## Rule

This branch adds no product code. The behavior is rule C1 of
[api68-query-proj-child-lookup.md](api68-query-proj-child-lookup.md),
together with its C2 rule at API 68. C1's conditions must all hold:

1. a saved Apex test, inside `System.runAs`, with no permission-set
   override;
2. a `WITH USER_MODE` parent query that selects `Id` and one child
   subquery through the exact `__r` custom relationship;
3. a parent `WHERE Id = <value>` and none of the extra parent or child
   clauses listed in C1;
4. a readable parent and child object, and an unreadable child lookup that
   defines the relationship;
5. source API 50.0–68.0 (at 50–61 and 68 also the captured shape that C1
   lists).

## Native rows

The oracle grid ran the two captured classes (`C11Q3R62C1`,
`C11Q3R67C1`), both methods (`childProjection`, `positiveChildProjection`),
at every API from 50.0 to 68.0. All 76 rows record the same diagnostic and
the same field map. `c11sharing_child_denied_grid/RUN-FACTS.txt` maps each
line to its grid key and `complete.jsonl` line.

- NATIVE lookup-map c11sharing_child_denied_grid/org.tsv:2-20 istest 50.0-68.0 (C11Q3R62C1 childProjection)
- NATIVE lookup-map c11sharing_child_denied_grid/org.tsv:21-39 istest 50.0-68.0 (C11Q3R62C1 positiveChildProjection)
- NATIVE lookup-map c11sharing_child_denied_grid/org.tsv:40-58 istest 50.0-68.0 (C11Q3R67C1 childProjection)
- NATIVE lookup-map c11sharing_child_denied_grid/org.tsv:59-77 istest 50.0-68.0 (C11Q3R67C1 positiveChildProjection)

## Coverage

`TestC11DeniedChildLookupEveryAPI` (`internal/apextest`) replays every row.
It fails on merge base `402bac5245` at APIs 50–61 and 68, where merge base
returns `{}`. The other axes (routes, sharing keywords, row counts, binds,
helpers, trigger origin, adjacent APIs, outside runAs, inline and dynamic
SOQL) are pinned by the child-lookup tests listed in
`api68-query-proj-child-lookup.md`. A source API below 50.0 runs at
effective API 50.0.

No shape is widened here. Every shape without a native row keeps the
result that the child-lookup rules give it.

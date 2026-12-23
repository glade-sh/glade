# API 68 query projections: denied child lookup

Base: `campaign/rolling-050b` (050b). Paths are relative to
`internal/apextest/testdata/conformance/`. The rule is stated on semantic
facts (query shape, security mode, entry route, API) and is derived only
from native rows in committed `org.tsv` files. Product code holds no
fingerprint, fixture path, hash table or fixture class name. A shape no
native row shows keeps the 050b behavior and is pinned by a test.

Citation format: `NATIVE <behavior> <path>/org.tsv:<line> <route> <api>`.
`istest` is a saved isolated Apex test. `query_projection_child/org.tsv`
holds the 221 child-lookup rows of the 2026-12-17 capture
(`capreq-api68-query-proj`); its Salesforce record ids are replaced by
stable `<id:Object:N>` placeholders.

## C1. Denied child lookup in getInaccessibleFields()

Base conditions (050b `userModeInaccessibleChildLookup`, unchanged): a
saved Apex test, inside runAs, with no permission-set override; a
`WITH USER_MODE` parent query that selects only `Id` and one child
subquery; the parent `WHERE` is the single predicate `Id = <value>` (no
NOT, range, semi-join, AND or OR); the parent has no ORDER BY, LIMIT,
OFFSET, TYPEOF, aggregate, GROUP BY, HAVING, FOR, ALL ROWS or USING SCOPE
clause; the child selects exactly `Id, Name` and has no WHERE, LIMIT,
OFFSET, nested subquery or TYPEOF; the parent and child objects are
readable and the child lookup that defines the relationship is not. The
query fails with `Didn't understand relationship '<rel>' in FROM part of
query call` and names that lookup in `getInaccessibleFields()`. 050b
applies this at APIs 62–67 and still does.

At APIs 50–61 and 68 the lookup entry is added only when the query also
matches the captured shape (`capturedChildLookupShape`):

- route: `Database.query`, run directly in the saved test method (not a
  helper method or a utility class);
- projection: the outer `Id` before the child subquery;
- relationship: the declared custom child relationship with its `__r`
  suffix and no other namespace;
- child: no ORDER BY, GROUP BY, HAVING, aggregate, FOR or USING SCOPE
  clause;
- predicate value: a literal, or a bind holding null, a String or an Id.

- NATIVE lookup-map c11sharing_child_denied/org.tsv:5 istest 50.0
- NATIVE lookup-map c11sharing_child_denied/org.tsv:6 istest 61.0
- NATIVE lookup-map c11sharing_child_denied/org.tsv:4 istest 68.0
- NATIVE diagnostic-deleted query_projection_child/org.tsv:28 istest 50.0
- NATIVE diagnostic-missing query_projection_child/org.tsv:54 istest 50.0
- NATIVE diagnostic-null query_projection_child/org.tsv:67 istest 50.0
- NATIVE diagnostic-String query_projection_child/org.tsv:145 istest 50.0
- NATIVE diagnostic-literal query_projection_child/org.tsv:171 istest 50.0

The query_projection_child rows record only the exception message. The
field map of the data, bind and consumer variants is recorded in
`child_lookup_denied_variants/org.tsv` (Pass = lookup in the map):

- NATIVE lookup-map child_lookup_denied_variants/org.tsv:2-5 istest 50.0 55.0 61.0 68.0 (0/1/2 visible children, soft-deleted, invisible and missing parent)
- NATIVE lookup-map child_lookup_denied_variants/org.tsv:6-9 istest 50.0 55.0 61.0 68.0 (Id, null and String binds, quoted Id literal, literal null)
- NATIVE lookup-map child_lookup_denied_variants/org.tsv:10-13 istest 50.0 55.0 61.0 68.0 (scalar SObject, typed list, SOQL for loop, lower-case text)
- NATIVE lookup-map child_lookup_denied_variants/org.tsv:14-23 istest 51.0-60.0
- NATIVE lookup-map child_lookup_denied_variants/org.tsv:24-32 istest 50.0 61.0 68.0 (with, inherited and no sharing keyword)
- NATIVE lookup-map child_lookup_denied_variants/org.tsv:33-35 istest 50.0 61.0 68.0 (custom child of Account)

## C2. Denied child lookup diagnostic at API 68

Conditions: source API 68, a saved test inside runAs, a `WITH USER_MODE`
query with no permission-set scope, a child subquery over a custom lookup
the user cannot read, and no other denied reference in the query. The
query fails with `Didn't understand relationship '<rel as written>'`
(`api68ChildRelationshipLookupDenied`). When the query writes the exact
`__r` relationship, `getInaccessibleFields()` holds `{<child>={<lookup>}}`;
the relationship written without `__r` keeps no field entry. APIs 50–66
already raise the message through `childRelationshipLookupDenied`.

- NATIVE relationship-inline query_projection_child/org.tsv:105 istest 68.0
- NATIVE relationship-no-suffix query_projection_child/org.tsv:209 istest 68.0
- NATIVE lookup-map child_lookup_api68_routes/org.tsv:2-12 istest 68.0 (inline
  child WHERE, LIMIT, ORDER BY, parent Name; scalar consumer; 0 and 2 rows;
  Account parent; nested runAs and runAs of the current user; with,
  inherited and no sharing; API 68 trigger; API 68 helpers called from tests
  at 50.0, 62.0, 67.0 and 68.0)

- NATIVE lookup-map child_lookup_api68_shapes/org.tsv:2 istest 68.0 (dynamic
  `Database.query`: plain, child ORDER BY Name, child first, `Name, Id`,
  child WHERE, child LIMIT, parent `Id !=`, same-class helper, utility class)

The child subquery decides whether the rule applies
(`api68ChildLookupClauseCaptured`). Its select list, WHERE, ORDER BY and
LIMIT are captured. A child OFFSET, HAVING, aggregate, TYPEOF, nested
subquery, FOR VIEW, FOR REFERENCE, ALL ROWS or USING SCOPE has no row; the
rule does not apply and the query keeps the 050b result. A child `GROUP BY`
or `FOR UPDATE` is rule C4, which applies before this rule.

An inline SOQL for loop with a bind fails instead with `Variable does not
exist: tmpVar1` and `{}` (`inlineSOQLForLoopChildLookupError`).

- NATIVE for-loop-bind child_lookup_api68_routes/org.tsv:3 istest 68.0
- NATIVE for-loop-bind child_lookup_api68_shapes/org.tsv:3 istest 68.0 (two
  binds, list batch, a bind only in the child WHERE, a null bind, a utility
  class, an API 68 trigger)

API 67, code outside runAs, an inline for loop with no bind, and a query
that names another denied field (for example a child `ORDER BY` on the
lookup) keep the 050b result.

## C3. Record bound to the Id predicate

Conditions: one-argument `Database.query`, source API 50–61 or 68, a saved
test inside runAs, `WITH USER_MODE`, a child subquery, and the single
predicate `Id = :record` where the record is of the queried custom object.
The call fails with `Invalid bind expression type of <object> for column
of type Id` before the query runs (`dynamicRecordBindIDColumnError`). The
API is the API of the class that runs the query.

- NATIVE invalid-record-bind query_projection_child/org.tsv:158 istest 50.0
- NATIVE invalid-record-bind query_projection_child/org.tsv:170 istest 68.0
- NATIVE invalid-record-bind child_lookup_api68_routes/org.tsv:7-24 (sharing
  keywords, API 68 trigger, helpers at 60.0 and 68.0, readable lookup, runAs
  of the current user, child ORDER BY, child first, parent Name, scalar
  consumer, SObject variable, unsaved record)

A custom child relationship written without `__r` over an unreadable lookup
fails first as `Didn't understand relationship '<rel>'` with `{}`.

- NATIVE relationship-before-bind child_lookup_api68_routes/org.tsv:17-20 istest 50.0 55.0 61.0 68.0
- NATIVE relationship-before-bind child_lookup_api68_shapes/org.tsv:4-6 istest 50.0 61.0 68.0 (with sharing inner
  class, utility with an SObject parameter, nested runAs, after-insert trigger)

APIs 62–67, code outside runAs, a query without a child subquery, and the
relationship without `__r` over a readable lookup keep the 050b result.

## C4. Child GROUP BY and FOR UPDATE in Database.query

Conditions: `Database.query(q)` with `WITH USER_MODE` in `q`, or
`Database.query(q, AccessLevel.USER_MODE)` with no security clause in `q`;
a saved test inside runAs (directly, in a helper, a utility class, an inner
`with sharing` class, nested runAs, or an after-insert trigger); source API
50–68; the root query `SELECT Id, (child) FROM <custom object> WHERE Id =
:bind` with a non-null Id or String bind and no other clause; a child
subquery over a custom lookup's exact `__r` relationship that selects plain
fields and has either `GROUP BY` over exactly those fields or `FOR UPDATE`,
and no other clause. Whether the reader can read the lookup does not matter.
The call fails before the query runs (`databaseQueryChildClauseError`):
`GROUP BY` with `only root queries support aggregate expressions`, `FOR
UPDATE` with `unexpected token: 'FOR'`, and `getInaccessibleFields()` is
`{}`.

- NATIVE child-clause-error child_subquery_clause/org.tsv:2-4 istest 50.0 61.0 68.0 (direct, helper, utility,
  with sharing inner, nested runAs, 2 rows, trigger origin)
- NATIVE child-clause-error child_subquery_clause/org.tsv:5-7 istest 61.0 67.0 68.0 (AccessLevel overload,
  `GROUP BY Name`, readable lookup)
- NATIVE child-clause-error child_subquery_clause/org.tsv:8-10 istest 50.0 55.0 62.0 (both overloads, lookup
  denied and readable)
- NATIVE child-clause-error child_lookup_api68_shapes/org.tsv:2 istest 68.0 (childGroupBy, childForUpdate)

Inline SOQL, `Database.queryWithBinds`, code outside runAs, system mode,
APIs below 50.0, a standard parent, the relationship without `__r`, and a
child `GROUP BY` or `FOR UPDATE` combined with WHERE, LIMIT, ORDER BY,
OFFSET or another FOR clause have no row and keep the 050b result.

## Kept at 050b

Pinned by `TestDeniedChildLookupNativeVariants` and
`TestDeniedChildLookupRouteBoundaries`:

| Shape | Native row | Result at 50 / 68 |
| --- | --- | --- |
| inline SOQL | org.tsv:93, 105; routes org.tsv:2 | diagnostic, `{}` / with the lookup (C2) |
| child ORDER BY Name | org.tsv:106 (message only); shapes org.tsv:2 | diagnostic, `{}` / with the lookup (C2) |
| child subquery before `Id` | org.tsv:119 (message only); shapes org.tsv:2 | diagnostic, `{}` / with the lookup (C2) |
| child `Name, Id` | org.tsv:132 (message only); shapes org.tsv:2 | diagnostic, `{}` / with the lookup (C2) |
| relationship without `__r` | org.tsv:197, 209 (message only) | suffixless diagnostic, `{}` (C2 at 68) |
| record bind at 62, 67 | none | diagnostic with the lookup |
| record bind outside runAs | none | diagnostic, `{}` |
| record bind, no child subquery | none | rows |
| inline, no `__r` at 67 | none | diagnostic with the lookup |
| inline, no `__r` at 68 outside runAs | none | rows |
| unknown namespace on the relationship | none | unsupported sObject, `{}` |
| helper method, utility at same API | org.tsv:210 (message only); shapes org.tsv:2 | diagnostic, `{}` / with the lookup (C2) |
| utility at another API | org.tsv:210 (message only) | diagnostic, `{}` |
| child ORDER BY lookup DESC | none | diagnostic, `{}` / missing column with the lookup |
| child WHERE, LIMIT; parent `Id !=` | 68: shapes org.tsv:2 | diagnostic, `{}` / with the lookup (C2) |
| child GROUP BY | clause org.tsv:2, 8; shapes org.tsv:2 | `only root queries support aggregate expressions`, `{}` (C4) |
| child FOR UPDATE | clause org.tsv:2, 8; shapes org.tsv:2 | `unexpected token: 'FOR'`, `{}` (C4) |
| child GROUP BY with LIMIT, FOR UPDATE with WHERE, FOR VIEW, FOR REFERENCE, OFFSET | none | diagnostic, `{}` at 50 and 68 |
| inline child FOR UPDATE at 68 | none | rows |
| inline child GROUP BY at 68 | none | unsupported aggregate child subquery |
| dynamic child GROUP BY or FOR UPDATE outside runAs, in system mode, at API 49, or with a root field besides `Id` | none | 050b result |
| inline for loop, no bind, at 68 | none | rows |
| inline for loop with a bind at 67 | none | rows |
| record bind, no `__r`, readable lookup | none | rows |
| API 49 | none | diagnostic, `{}` |

Anonymous Apex and queries outside runAs keep the unchanged 050b
conditions.

## Not decided by the captures

| Question | Deciding capture |
| --- | --- |
| Field map of the message-only variants at 50–61 | `getInaccessibleFields()` for the inline, child ORDER BY, child-first and helper variants at 55.0 |
| Child GROUP BY and FOR UPDATE inline, outside runAs, or combined with other child or root clauses | the same queries at 50.0 and 68.0 |
| Inline for loop with no bind at 68 | the loop at 68.0 |
| API 67 and code outside runAs for C2 and C3 | the same queries at 67.0 and without runAs |

## Regression coverage

| Test (`internal/apextest`) | Rule |
| --- | --- |
| `TestDeniedChildLookupNativeVariants` | C1 at 50 and 68 and every 050b boundary above, plus API 49 |
| `TestC11DeniedChildLookup` | C1 lookup map at 50, 61, 62, 67, 68 |
| `TestDeniedChildLookupVariantsNative` | C1 lookup map, every row of `child_lookup_denied_variants/org.tsv` |
| `TestDeniedChildLookupRouteBoundaries` | C2 and C3 at 50 and 68, and their 62, 67 and outside-runAs boundaries |
| `TestChildLookupAPI68RoutesNative` | C2 map, for loop and C3, every row of `child_lookup_api68_routes/org.tsv` |
| `TestChildLookupAPI68ShapesNative` | C2 map and child clause errors, for-loop shapes, no-`__r` record bind routes: every row of `child_lookup_api68_shapes/org.tsv` |
| `TestChildSubqueryClauseNative` | C4, every row of `child_subquery_clause/org.tsv` |
| `TestChildLookupAPI68RouteBoundaries` | inline for loop without bind at 68 and with bind at 67; no-`__r` record bind with a readable lookup; C4 cells (readable lookup, API 67, readable FOR UPDATE) and its boundaries (inline, outside runAs, system mode, API 49, extra root field, `queryWithBinds`) |

Capture requests: `docs/api68/api68-query-proj-child-lookup-capture-requests.tsv`.
Evidence: `docs/native-evidence/inaccessible_child_lookup/native-run.md`.

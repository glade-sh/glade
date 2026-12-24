# Stock outbound template view model

N means `internal/apextest/testdata/conformance`. Line numbers count the
header. S means N/outbound_template_stock_view/org.tsv. P means
N/outbound_template_stock_view_plain/org.tsv. R means
N/outbound_template_stock_view_range/org.tsv. T means
N/outbound_template_stock_view_static/org.tsv, D its describe/org.tsv and I
N/outbound_template_stock_view_inline/org.tsv.

## Compiler

From API 63.0 the type compiles on every route: declarations, `new`, casts,
class literals, `SObjectType` and field tokens, and inline SOQL. Before 63.0
it is an unknown type. It has the 17 fields of its describe (D) and no
`Name` or audit field. Only `Id` can be written in Apex. `insert`, `update`
and `delete`, `FOR UPDATE`, `COUNT(field)` and SOSL on the view are compile
errors (T, I).

Glade adds the type to an analysis when the project's own source names it and
all source that does has API 63.0 or later. In a project that also names it in
older source, which Salesforce rejects, the type stays unknown everywhere.

## Rule

A query on `OutboundEngagementTmplView` reads a query-local view when all of
these hold:

- the org declares no features, or only the captured Developer shapes
  (Developer, LiveAgent, LiveMessage), and the project does not define the
  view;
- the query runs in a saved test or in a transaction that Execute Anonymous
  started, outside async Apex;
- the class that holds an inline query has an API from 63.0 to 68.0; for a
  dynamic query every frame on the call stack has the same one;
- the query selects fields of the view, or is a `COUNT()`;
- the only clauses besides `WHERE` and `ORDER BY` are `LIMIT`, `OFFSET` and
  `WITH USER_MODE`, for an inline query also `WITH SYSTEM_MODE` and `WITH
  SECURITY_ENFORCED`, or `WITH SYSTEM_MODE` on an Execute Anonymous
  `COUNT()`.

The view holds 15 stock rows in a `SeeAllData=true` test and in Execute
Anonymous, in the same order in every org (D, T `order`). It is empty in an
isolated test. `LIMIT`, `OFFSET` and an `ORDER BY` on another field than `Id`
are ignored. `WHERE` applies. Sharing keywords,
`runAs`, triggers, an `AccessLevel` argument and `WITH USER_MODE` do not
change the result.

The rows are SObjects of type `OutboundEngagementTmplView` in every class at
those APIs: `get('Id')`, `getSObjectType()` and `List<SObject>` conversion
work. Their ids start with the key prefix `1z9`, and `Id.getSObjectType()`
on one of them names the view. In top-level Execute Anonymous and directly
in a `SeeAllData` test method, outside `runAs`, `Id.getSObjectType()` names
the view for any Id with that prefix that no org object holds.

`Database.countQuery` throws `ExternalObjectException` in a `SeeAllData`
test and returns 0 in an isolated test. A `WHERE Id` filter, `LIMIT` and an
`AccessLevel` argument do not change that. In Execute Anonymous it throws
`ExternalObjectException` with no access mode, with or without `WHERE Id`
and `LIMIT`, and with `AccessLevel.USER_MODE` or `WITH USER_MODE`. It throws
`SecurityException` with `AccessLevel.SYSTEM_MODE` or `WITH SYSTEM_MODE`.

In a `SeeAllData` test, these inserts can reference a stock id through a
lookup to the view: `Database.insert(list, false)`,
`Database.insert(list, Boolean, AccessLevel.SYSTEM_MODE)` and the `insert`
statement.

Evidence: S:2-11 (APIs 63.0 and 68.0: inserts, rows as SObjects, context,
isolation, sharing), S:12-26 (APIs 62.0, 63.0 and 68.0: query axes, count,
sharing keywords, isolation), S:27-29 (Execute Anonymous), P:2-5 (APIs
63.0 and 68.0, plain Developer: Id shape, `WHERE Id` binds, count
variants, two-row inserts, isolation), P:6-7 (Execute Anonymous: `WHERE Id`
binds and count), P:8-9 (Execute Anonymous: Id shape, count variants,
`SYSTEM_MODE` count), R:2-7 (Execute Anonymous, APIs 63.0-68.0: Id shape,
prefix Id, count access modes), R:8-13 (`SeeAllData` test, APIs
63.0-68.0: Id shape, prefix Id), and
N/nulls_order_outbound_resource/org.tsv:2-20.

## Unchanged

These cells have no native row and keep merge-base behavior, an unsupported
object:

- relays across different source APIs;
- `COUNT(Id)` and other aggregates, `FOR UPDATE` and `WITH
  SECURITY_ENFORCED` in a dynamic query;
- `Database.countQuery` in Execute Anonymous with both an `AccessLevel`
  argument and a `WITH` clause, or with `AccessLevel.USER_MODE` or a `WITH`
  clause together with `WHERE`, `ORDER BY`, `LIMIT` or `OFFSET`;
- `WITH SYSTEM_MODE` in a dynamic query outside an Execute Anonymous
  `COUNT()`;
- async Apex;
- other org feature shapes, and projects that define the view.

The inserts `Database.insert(list)`,
`Database.insert(list, false, AccessLevel.USER_MODE)` and `insert as user`
still reject a stock id. The `SecurityException` message is not in the rows;
the `ExternalObjectException` message is the one of an inline `COUNT()`. The
global describe of a `SeeAllData` test does not list the view. An Id with the
`1z9` prefix that the view did not return resolves as before in an isolated
test, at API 62.0, in a helper class, in `runAs`, in a trigger, and in
every use other than `Id.getSObjectType()`. The inserts from Execute
Anonymous keep merge-base validation.

The rows do not show `Promotion` describe availability in an undeclared
project shape. A probe that inserts a `Promotion` parent behaves as it did
before this model.

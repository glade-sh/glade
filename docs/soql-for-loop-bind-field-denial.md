# SOQL for-loop bind error for denied fields

A static SOQL for-loop can run in user mode, either through `WITH USER_MODE`
or through the default access mode at API 67.0 and 68.0. If the user cannot
read a root custom field, Salesforce does not report the usual missing-column
`QueryException` when the query binds an Apex variable in WHERE. It reports:

```
System.QueryException: Variable does not exist: tmpVar1
```

`getInaccessibleFields()` then returns an empty map.

## Rule

Glade rewrites the exception only when all of these hold:

- The loop iterates a static `[SELECT ...]` expression. The record loop
  variable and the `List<SObject>` loop variable both count.
- WHERE compares a field of the root object with an Apex bind. One bind and
  two binds were captured. The bound field may be the denied field.
- The query raised the user-mode denial for root fields. Every entry of
  `getInaccessibleFields()` is under the root object, and the message is the
  missing-column text for one of them.
- The method that holds the loop runs at API 50.0 through 68.0.
- Every Apex frame on the call chain, and an Execute Anonymous caller, runs
  at that same API. The captures ran the caller and the loop class at one
  API.

The text is always `tmpVar1`, including for the second loop in a method and
for a query with two binds. Row count (0, 1, 2), `with sharing`,
`without sharing`, `System.runAs`, a loop in the test method itself, an
uncaught exception and a call from Execute Anonymous all give the same
result.

## Unchanged shapes

These keep the missing-column exception and its inaccessible-field map:

- the same query assigned to a list;
- a loop without a bind;
- `Database.query` with a bind in a for-loop;
- `WITH SYSTEM_MODE`, which reads the field.

A top-level Execute Anonymous loop does not compile, natively and in Glade.

Known gap, outside this rule: natively the same loop in a trigger body also
reports the bind error. Glade does not yet apply the user-mode field check in
a trigger body, so that loop runs without an exception there.

Shapes with no capture keep their merge-base behavior: a loop whose only
bind is in LIMIT, relationship-path denials, an unreadable root object,
aggregate queries, APIs below 50.0, and a call chain that mixes API versions
(for example a 60.0 test calling a 68.0 loop class, or 68.0 to 60.0 to 68.0).

## Evidence

- `internal/apextest/testdata/conformance/soql_for_loop_bind_denial/org.tsv`
  rows 2–13 (istest and anonymous; APIs 50.0, 66.0, 67.0, 68.0).
- `internal/apextest/testdata/conformance/flow_observer/org.tsv` rows 323
  and 459 (three denied fields in one loop query, APIs 67.0 and 68.0).

Tests: `internal/apextest/soql_for_loop_bind_denial_native_test.go`,
`internal/apextest/soql_for_loop_bind_denial_boundary_test.go`,
`internal/gladecli/exec_soql_for_loop_bind_denial_test.go` and
`TestFlowObserverWithheldGrantNativeConformance`.

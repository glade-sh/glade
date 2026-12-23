# Nested semi-join in a child relationship subquery (APIs 50 to 68)

Capture paths are relative to `internal/apextest/testdata/conformance/`.

## Rule

A semi-join sub-select whose own WHERE holds another `IN (SELECT ...)` is
rejected with

    Nesting of semi join sub-selects is not supported

Static SOQL does not compile in anonymous Apex or in a saved class, at every
API from 50.0 to 68.0. A saved class with this query fails the deploy, and no
test runs. Glade already gave this message before this branch (`soql`
`semiJoinNestingRejection`). The `q3semijoin` rows replay unchanged:

- NATIVE semi-join-nesting q3semijoin/org.tsv:16 anonymous 62.0
- NATIVE semi-join-nesting q3semijoin/org.tsv:19 class_compile 67.0
- NATIVE semi-join-nesting q3semijoin/org.tsv:38 anonymous 50.0
- NATIVE semi-join-nesting q3semijoin/org.tsv:48 class_compile 50.0

## Deploy position and text

The deploy failure of a saved class has its own position and text only for
the one class shape the rows show. All of these must hold:

1. The route is a saved class (the Metadata API deploy). Saved triggers
   have no row and keep the merge-base diagnostic.
2. The file holds one SOQL query.
3. The class is a top-level `@IsTest` class with no sharing keyword, and
   the query initializes a local variable directly in a method body:
   `List<Account> rows = [`.
4. The query is `SELECT <field>, (<child subquery>) FROM <object>` with
   nothing after the object, on one line, with upper case keywords, single
   spaces and no bind.
5. The nested select is the third parenthesis level, inside the child
   relationship subquery:
   `SELECT Id, (SELECT ... FROM Contacts WHERE Id IN (SELECT ... WHERE X IN (SELECT Id FROM Obj))) FROM Account`.
6. The query text starts right after `[`, and no comment comes before the
   nested object.

Then the failure is at the `[`. The text is the native excerpt: about 30
characters either side of the nested object, cut at whitespace. A caret sits
under that object, followed by `ERROR at Row:1:Column:<n>`, where n is the
object's 1-based column in the query text, and then the message.

- NATIVE semi-join-nesting-deploy semi_join_nesting/org.tsv:2 deploy 50.0
- NATIVE semi-join-nesting-deploy semi_join_nesting/org.tsv:39 deploy 68.0
- NATIVE grid loose-027ce5c7996a77f8a12d277a|68.0 (and the two other grid
  probes of the same deploy, 50.0 to 68.0, 114 rows)

## Kept at merge base (no row)

- Anonymous Apex: the plain message. The rows keep only the final line.
- A saved trigger: the plain message at the query start.
- A nested semi-join in the main WHERE: the existing excerpt at the query
  start. The one native row there has a bind and an anonymous position.
- A space after `[`, a bind, a line break, a comment, a double space or
  lower case keywords: the plain message at the query start.
- Another outer select list (no field, or two fields), or a WHERE, ORDER BY
  or LIMIT after the outer object: the plain message at the query start.
- A `return`, a `for` loop, an assignment, a nested block, an inner class,
  a class with a sharing keyword or without `@IsTest`: the plain message at
  the query start.
- Two queries in one class: the plain message at each query start.
- A capture of these shapes (APIs 50.0, 60.0, 68.0) failed to deploy, as the
  observable is the deploy failure itself, so the run is not evidence. They
  stay at merge base until a deploy-capable capture records them.
- Dynamic SOQL: `System.QueryException` with the plain message
  (`child_contact_semijoin` rows, unchanged).

## Code and tests

- `internal/sema/semi_join_diagnostics.go`: `semiJoinChildNestingDiagnostic`,
  `semiJoinChildNestingSite`, `semiJoinChildNestingQueryShape`,
  `semiJoinChildNestedObjectOffset`, `semiJoinChildNestingMessage`.
- `internal/apextest/semi_join_nesting_native_conformance_test.go`: the
  native deploy rows, one boundary test per condition, and
  `TestSemiJoinNestingDeployUncapturedShapesKeepMergeBase` for the shapes
  with no trustworthy row, and `TestSemiJoinNestingDeployWithCoDeployedClasses`,
  which deploys the whole class set of the grid deploys and checks the two
  `Q3QueryNested` failures against the rows.
- `internal/apextest/semi_join_or_operator_native_conformance_test.go`
  (`TestSemiJoinNestingQ3NativeConformance`): replay of the 38 `q3semijoin`
  nesting rows.

## Key closure

The deploy gate cannot replay the three grid keys
(`NOT_REPLAYABLE: non-class or duplicate class source`, H-DEPLOY-REPLAY).
Their other component failures (`Q3QueryWindow*`, `Q3Reject*`, `Q3Wrapper*`)
belong to other behaviors.

A manual `glade check --json` of the staged key projects (classes plus the
page, API 68.0) gives the native `Q3QueryNested62` and `Q3QueryNested67`
failures for all three keys. The keys still differ from native on 14 of their
16 native component failures, which belong to four other behaviors:

- `Q3QueryWindow*`: `LIMIT` inside a semi-join sub-select (native "Missing ')'
  at 'LIMIT'" at 2:117 and "Extra 'FROM', at ')'." at 2:125; Glade "Unexpected
  token 'rows'." at 2:23).
- `Q3Reject*`: semi-join with `OR`; the column is 92 natively, 93 in Glade.
- `Q3WrapperProbe*`: unknown custom object type as a generic argument
  ("Invalid type" at 2:64) and "Variable does not exist" at 3:81.
- `Q3WrapperTest*`: "Dependent class is invalid and needs recompilation".

The test-route fallback replay reports "tests ran" because the local compile
gate leaves out failing classes the requested test class does not use. That
is a stated local contract, not something this branch changes. The keys close
only when those four behaviors land on their own branches.

# Semi-join sub-select combined with OR

Capture paths are relative to `internal/apextest/testdata/conformance/`.

## Rule

A WHERE expression is rejected when all of these hold:

1. It is the WHERE of the main query or of a child relationship subquery.
2. It holds `field IN (SELECT ...)` or `field NOT IN (SELECT ...)`.
3. An OR is an ancestor of that join. The join may be either OR operand.
4. No ungrouped AND sits between the OR and the join. The ungrouped
   `x AND join OR y` form is a syntax rejection with another message.

The message depends on parenthesized groups. A group is an AND or OR
expression in parentheses; parentheses around the join alone do not make
one. If no group strictly below the WHERE root is on the path to the join,
the message is:

    Semi join sub-selects are not allowed with the 'OR' operator

Parentheses around the whole WHERE do not count, and neither do
parentheses around the join alone: `(join) OR x` and `x OR (join)` give
this message. If some group below the root is on the path, the message is:

    Semi join sub-selects are only allowed at the top level WHERE expressions and not in nested WHERE expressions.

The captured cases of the second form are: an OR group on either side of
the top-level AND, a group under a top-level OR, a group two levels down, a
group inside a parenthesized whole WHERE, a three-operand group, a join in
an inner AND group, an AND group on either side of a top-level OR, and a
parenthesized join inside such a group. An anti-join, a join on a
reference field and a second join elsewhere in the WHERE give the same
result.

Static SOQL fails to compile on the anonymous, saved-class and @IsTest
routes. The same string in `Database.query`, `Database.countQuery`,
`Database.getQueryLocator` and `Database.queryWithBinds` throws a
`QueryException` with the same text. The rule holds at APIs 50.0 through
68.0.

- NATIVE semi-join-or semi_join_or_operator/child/org.tsv:2 anonymous 50.0
- NATIVE semi-join-or semi_join_or_operator/child/org.tsv:8 istest 67.0
- NATIVE semi-join-or semi_join_or_operator/child/org.tsv:17 istest 68.0
- NATIVE semi-join-or q3semijoin/org.tsv:9 class_compile 67.0
- NATIVE semi-join-or-notin semi_join_or_operator/child/org.tsv:22 istest 50.0
- NATIVE semi-join-or semi_join_or_operator/dynamic/org.tsv:22 istest 50.0
- NATIVE semi-join-or-group-whole semi_join_or_operator/root/org.tsv:22 istest 50.0
- NATIVE semi-join-or-group-nested semi_join_or_operator/root/org.tsv:2 anonymous 50.0
- NATIVE semi-join-and-or-group-nested semi_join_or_operator/root/org.tsv:17 istest 68.0
- NATIVE semi-join-or-group-nested child_semijoin_matrix/b/org.tsv:25 istest 67.0
- NATIVE semi-join-or-group-nested semi_join_or_operator/dynamic/org.tsv:16 istest 67.0
- NATIVE semi-join-or-group-under-or semi_join_or_operator/placement/org.tsv:2 anonymous 50.0
- NATIVE semi-join-or-parenthesized-join semi_join_or_operator/placement/org.tsv:15 anonymous 67.0
- NATIVE semi-join-or-ungrouped-and semi_join_or_operator/child/org.tsv:30 istest 50.0
- NATIVE semi-join-or-paren-join semi_join_or_operator/group_shapes/org.tsv:2 anonymous 50.0
- NATIVE semi-join-or-paren-join semi_join_or_operator/group_shapes/org.tsv:6 anonymous 67.0
- NATIVE semi-join-or-paren-join semi_join_or_operator/group_shapes/org.tsv:16 anonymous 68.0
- NATIVE semi-join-or-paren-join semi_join_or_operator/group_shapes/org.tsv:33 anonymous 67.0
- NATIVE semi-join-or-paren-join semi_join_or_operator/group_shapes/org.tsv:39 istest 67.0
- NATIVE semi-join-or-group-and-nested semi_join_or_operator/group_shapes/org.tsv:8 anonymous 50.0
- NATIVE semi-join-or-group-and-nested semi_join_or_operator/group_shapes/org.tsv:42 istest 67.0
- NATIVE semi-join-or-group-antijoin semi_join_or_operator/group_shapes/org.tsv:17 anonymous 50.0
- NATIVE semi-join-or-group-reference semi_join_or_operator/group_shapes/org.tsv:21 anonymous 67.0
- NATIVE semi-join-or-two-joins semi_join_or_operator/group_shapes/org.tsv:27 anonymous 67.0
- NATIVE semi-join-or-dynamic-entry semi_join_or_operator/group_shapes/org.tsv:35 anonymous 62.0

## Status

When the branch started, the OR rejection was already implemented in
`internal/soql/semi_join_boolean.go`. It matched every OR-message row at
50.0 through 68.0. HEAD gave the OR message for a join under OR inside a
parenthesized group. Native gives the nested-WHERE message there. The
branch changes that precedence in the shared SOQL validator, which serves
static and dynamic SOQL, the test runner and the server.

## Not changed

- A parenthesized join with no OR keeps the merge-base result.
- A doubly parenthesized join under a top-level OR, and a parenthesized
  join under an OR that is the whole parenthesized WHERE, keep the
  merge-base OR message. No row shows them.
- An ungrouped AND inside an OR group keeps the merge-base syntax
  rejection.
- For the ungrouped `x AND join OR y` form, Glade and native both reject.
  The texts differ: native says `Expecting ')' but was: 'OR'` and
  `Unexpected token '<'.`. That parser-message behavior is out of scope
  here.

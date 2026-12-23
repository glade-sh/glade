# Absent-namespace qualified type model

Each observation below comes from a Developer scratch org with an empty
namespace (`"namespace": ""` in the capture project) and no installed
package. Support classes and the observer share one source API. The
captures cover saved @IsTest classes and anonymous Apex at 50, 66, 67 and
68. They do not cover triggers, flows, async work, mixed source versions or
an org with an installed package.

N means `internal/apextest/testdata/conformance`. Line numbers count the
header.

## Compile rule

A type reference fails to compile with `Invalid type: <reference>` when all
of these hold:

1. the reference has a leading qualifier segment;
2. that qualifier is not a namespace the org knows: not the project
   namespace, not a loaded sub-project namespace, not a dependency;
3. the reference is in a type position: local declaration, `new`, class
   literal, `implements`, field, constructor parameter or return type.

The message repeats the reference as written, including its letter case.
The rest of the reference does not matter. Public, global and private inner
types, top-level classes, enums and interfaces all reject the same way.
`with sharing` and a `System.runAs` block change nothing. The rule is the
same at every captured API.

    NATIVE absent-qualifier-inner N/absent_namespace_qualified_types/org.tsv:2-17 istest 50,66,67,68
    NATIVE absent-qualifier-top-level N/absent_namespace_qualified_types/org.tsv:18-25 istest 50,66,67,68
    NATIVE absent-qualifier-spelling N/absent_namespace_qualified_types/org.tsv:26-29 istest 50,66,67,68
    NATIVE absent-qualifier-positions N/absent_namespace_qualified_types/org.tsv:30-41 istest 50,66,67,68
    NATIVE absent-qualifier-anonymous N/absent_namespace_qualified_types/org.tsv:46-57 anonymous 50,66,67,68
    NATIVE absent-qualifier-members N/absent_namespace_qualified_types_matrix/org.tsv:2-5 istest 50,66,67,68
    NATIVE absent-qualifier-sharing-runas N/absent_namespace_qualified_types_matrix/org.tsv:6-13 istest 50,66,67,68

The same types without the qualifier compile and run.

    NATIVE unqualified-control N/absent_namespace_qualified_types/org.tsv:42-45 istest 50,66,67,68
    NATIVE unqualified-control N/absent_namespace_qualified_types/org.tsv:58-61 anonymous 50,66,67,68

A qualifier that the project or a loaded sub-project declares resolves.

    NATIVE own-qualifier N/subproject_namespace_runtime/org.tsv:2-3,5-6 anonymous,isTest 62,67

## Two-part references

A second capture uses an unnamespaced source class `QcsFlat` with an inner
class `Pn` and names it as `qcsAbsentNs.QcsFlat`. The class literal
`qcsAbsentNs.QcsFlat.class` fails with `Invalid type: qcsAbsentNs.QcsFlat`,
whether it is a call receiver, assigned to a `Type` or compared.
`extends qcsAbsentNs.QcsFlat` fails the same way. `instanceof`, a cast and a
generic argument that name `qcsAbsentNs.QcsFlat.Pn` fail with
`Invalid type: qcsAbsentNs.QcsFlat.Pn`. The static receiver
reports `Variable does not exist: qcsAbsentNs.QcsFlat`.

    NATIVE two-part-literal N/absent_namespace_type_positions/org.tsv:2-9 istest 50,66,67,68
    NATIVE two-part-positions N/absent_namespace_type_positions/org.tsv:10-25 istest 50,66,67,68
    NATIVE two-part-static-receiver N/absent_namespace_type_positions/org.tsv:26-29 istest 50,66,67,68
    NATIVE two-part-literal N/absent_namespace_type_positions/org.tsv:30-37 anonymous 50,66,67,68
    NATIVE two-part-instanceof N/absent_namespace_type_positions/org.tsv:38-41 anonymous 50,66,67,68

A non-test class that returns `qcsAbsentNs.QcsFlat.class` fails to save the
same way. The local inner literal `QcsFlat.Pn.class` resolves and
`getName()` returns `QcsFlat.Pn`.

    NATIVE two-part-literal-class N/absent_namespace_type_position_boundaries/org.tsv:6-9 istest 50,66,67,68
    NATIVE local-inner-literal N/absent_namespace_type_position_boundaries/org.tsv:2-5 istest 50,66,67,68
    NATIVE local-inner-literal N/absent_namespace_type_position_boundaries/org.tsv:10-13 anonymous 50,66,67,68

## Outside this rule

The receiver of a static call (`ns.Outer.method()`) reports
`Variable does not exist: ns.Outer`. That is a different message. A type that exists but is hidden from
the caller reports `Type is not visible`. That rule is modeled separately.

`Type.forName` is a runtime lookup and never raises this compile error.
With a dotted absent qualifier it returns null at every captured API. The
two-argument form with an absent namespace returns the local type at 50 and
null at 66 to 68. The unqualified lookup returns the local type.

    NATIVE forname-dotted N/absent_namespace_qualified_types_matrix/org.tsv:14-17 istest 50,66,67,68
    NATIVE forname-dotted N/absent_namespace_qualified_types_matrix/org.tsv:26-29 anonymous 50,66,67,68
    NATIVE forname-two-arg N/absent_namespace_qualified_types_matrix/org.tsv:18-21 istest 50,66,67,68
    NATIVE forname-two-arg N/absent_namespace_qualified_types_matrix/org.tsv:30-33 anonymous 50,66,67,68
    NATIVE forname-unqualified N/absent_namespace_qualified_types_matrix/org.tsv:22-25 istest 50,66,67,68

At 50 the capture ran per-version copies of each class, so the org printed
`ITPOuter_50.Pn`. The API 50 test removes that suffix before comparing.

## Glade

`sema` applies the compile rule on the named, @IsTest-runner and anonymous
routes, and the VM returns the captured `Type.forName` results. The rows are
pinned by `internal/apextest/absent_namespace_qualified_type_native_test.go`.

Before this change Glade accepted the two-part class literal outside a bare
anonymous expression: `qcsAbsentNs.QcsFlat.class.getName()` ran on both
routes, and the assigned literal compiled in a class. `sema` now rejects a
two-part class literal `Q.T.class` when Q names no known namespace, no
project source namespace and no type, and T names an unnamespaced source
class. Other two-part literals keep their previous result:
`Outer.Inner.class`, `ownNs.Outer.class`, and a foreign qualifier over a
class in a namespaced project. `internal/apextest/absent_namespace_type_positions_native_test.go`
compares the rows and pins those boundaries.

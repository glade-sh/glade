# Packaged reference errors: message and caret

This note extends the absent-namespace model in
[api67-package-invalid-type-model.md](api67-package-invalid-type-model.md).
That note decides when a qualified reference fails. This one fixes which
error a deployment reports and where its caret sits.

The rows are native deployment receipts from a Developer scratch org with an
empty namespace and no installed package. Each receipt lists every component
failure with its line and column. The receipts are identical at every API
from 50.0 to 68.0. Class and member names are synthetic, renamed with names
of the same length, so line and column are the ones the org reported. The
qualifier `pkgabsent1` is a namespace the org does not know.

N means `internal/apextest/testdata/conformance/packaged_reference_errors`.
Line numbers count the header. Ranges per API: `own` 50.0 is lines 2-20 and
each later API adds 19; `provider` 50.0 is lines 363-401 and each later API
adds 39.

## Scope

Every rule below holds only when all of these hold:

1. the code is in a named class body (a class or an `@IsTest` class);
2. the class API is 50.0 to 68.0;
3. the reference is written `Q.T` or `Q.T.U`, one identifier per segment;
4. `Q` is not a local, parameter or field, not a type, not the project
   namespace, not a loaded sub-project namespace and not a dependency
   namespace;
5. `T` (or `T.U`) names a source type with no namespace;
6. the absent-namespace model rejects the spelling.

Anonymous Apex, triggers, API 49.0 and below, a remainder that names no
source type, and a four-segment reference keep their earlier results.

## Static receiver

A call `Q.T.m(...)` reports `Variable does not exist: Q.T` at `Q`. The caret
follows the reference wherever it sits in the statement: inside an argument,
after a string concatenation, or in a second statement on the same line.

    NATIVE static-receiver N/org.tsv:1070-1075,1077,1087,1090 deploy 68.0
    NATIVE static-receiver N/org.tsv:1092-1097,1099,1101-1102 deploy 68.0
    NATIVE static-receiver N/org.tsv:351 deploy 68.0

## Constructor

`new Q.T.U()` outside a rejected declaration reports
`Invalid type: Q.T.U` once, at the `new` token.

    NATIVE constructor N/org.tsv:1091,1100 deploy 68.0

A two-segment `new Q.T()` in an argument was not captured in a kept class.
It keeps its earlier caret.

## Rejected local declaration

A local declared as `Q.T v` or `Q.T.U v` reports `Invalid type` at the type,
as before. Native reports nothing for its initializer. The local stays
declared with its written type, so later uses fail on the local:

- `v.m(...)` reports `Variable does not exist: v` at `v`;
- `String.valueOf(e)`, where the local's type names a source enum, reports
  `Method does not exist or incorrect signature: void valueOf(Q.T) from the
  type String` at `valueOf`;
- a declaration `T.U w = v` reports
  `Illegal assignment from Q.T.U to T.U` at `w`.

```
NATIVE declaration-member-call N/org.tsv:350,353,355,357,361 deploy 68.0
NATIVE declaration-member-call N/org.tsv:1066,1082 deploy 68.0
NATIVE declaration-valueof N/org.tsv:359 deploy 68.0
NATIVE declaration-assignment N/org.tsv:1085 deploy 68.0
```

Not captured, so unchanged: a non-enum local passed to `String.valueOf`, an
assignment statement `w = v`, a field or chained use `v.f.m()`, and a local
whose type names no source type.

## Tests

- `TestPackagedReferenceErrorsNativeDeployRows` compares every row at every
  API, per project.
- `TestPackagedReferenceErrorsRuleConditions` holds one synthetic case per
  rule at 50.0, 60.0 and 68.0.
- `TestPackagedReferenceErrorsMergeBaseBoundaries` pins the earlier result
  for API 49.0, a missing remainder, an unqualified missing type, a
  three-segment class literal, two- and four-segment constructors, a non-enum
  `String.valueOf`, an assignment statement, the project's own namespace,
  anonymous Apex and a trigger.

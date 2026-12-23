# Reserved declared identifiers

Each observation below comes from a fresh Developer scratch org with an
empty namespace. The synthetic sources are saved `@IsTest` classes and
anonymous blocks. Each class runs at its own API version. The rows do not
cover triggers, flows, runAs, sharing modes, managed packages or mixed
source versions.

N means `internal/apextest/testdata/conformance`.

## Rule

Salesforce rejects the source with `Identifier name is reserved: <name>`
when all of these conditions hold:

1. The name is in the Apex reserved-word table. The match ignores case.
2. The name is the declared name of a class (top level or inner), a field,
   a local variable or a method parameter. In anonymous Apex, it is the name
   of a local variable.
3. The declaration is not a method name. A method named `outer` compiles
   and runs.

The message keeps the declaration's spelling: `OUTER` is reported as
`OUTER`. A name that only contains a reserved word, such as `Outers`,
compiles. The top-level error is reported at the name token, line 1,
column 14 for `public class Outer`.

    NATIVE reserved-top-level-class N/namespace_forname_independent/org.tsv:2242 named 62.0
    NATIVE reserved-top-level-class N/namespace_forname_independent/org.tsv:2244 named 67.0
    NATIVE reserved-inner-class N/reserved_identifier_declarations/org.tsv:2-5 istest 50,66,67,68
    NATIVE reserved-spelling N/reserved_identifier_declarations/org.tsv:6-9 istest 50,66,67,68
    NATIVE reserved-field N/reserved_identifier_declarations/org.tsv:10-13 istest 50,66,67,68
    NATIVE reserved-local N/reserved_identifier_declarations/org.tsv:14-17 istest 50,66,67,68
    NATIVE reserved-parameter N/reserved_identifier_declarations/org.tsv:18-21 istest 50,66,67,68
    NATIVE method-name-exempt N/reserved_identifier_declarations/org.tsv:22-25 istest 50,66,67,68
    NATIVE namesake-accepted N/reserved_identifier_declarations/org.tsv:26-29 istest 50,66,67,68
    NATIVE reserved-local N/reserved_identifier_declarations/org.tsv:30-33 anonymous 50,66,67,68
    NATIVE namesake-accepted N/reserved_identifier_declarations/org.tsv:34-37 anonymous 50,66,67,68

## Glade model

The parser emits `APEXPARSE002` from
`third_party/glade-apex-parser/reserved_identifiers.go`. It uses the word
table and the method-name exemption in `reserved_identifier_words.go`. Glade
already matched every row above at merge base `d3ae486dc9`. This change
adds no product code. The tests in
`internal/apextest/reserved_identifier_declarations_native_conformance_test.go`
pin this behavior.

## Not modeled

The grid cluster (U0004) differs only because of how the deploy and the
test runner relate. Salesforce failed the whole deployment because one
companion class declared `class Outer`. Glade's dependency-scoped compile
gate excludes that class and still runs unrelated selected tests. The gate
is documented in `internal/apextest/compile_gate.go`, and the companion
ledger `N/g3fix_ledger/fixture_companion_deployments` records the case. The
compile diagnostic itself matches at every API from 50 through 68. Changing
deployment atomicity is a separate behavior and is out of scope here.

Other reserved words in other contexts (enum constants, properties,
trigger names, for-each variables) follow the same parser rule at merge
base. No row in this capture covers them.

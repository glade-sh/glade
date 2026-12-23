# Static SOQL over an absent custom object

A static SOQL query whose own FROM names a local custom object or custom
share that the org lacks does not compile. Salesforce reports
`Invalid type: Schema.<name>` at the opening bracket of the query. The
spelling is the source spelling. The captures ran in a Developer scratch org
that declared one custom object, `Widget__c`, and no other custom object.

N means `internal/apextest/testdata/conformance/invalid_type_sobject_soql`.
Line numbers count the header.

## Rule

Glade reports the native text when all of these hold:

1. The query is a bracket literal. `Database.query` and `Database.countQuery`
   stay run-time `QueryException` answers.
2. The object is the statement's own FROM: the name right after
   ` FROM ` outside every parenthesised subquery. Child and semi-join
   subqueries keep the earlier message.
3. The project declares object metadata and does not declare the object.
   A project with no object metadata cannot prove absence.
4. The name is `X__c` or `X__Share` with no namespace prefix.
5. The requested API is 50.0 through 68.0. Glade runs older source at the
   50.0 floor, so the check reads the version before the floor.

Anonymous Apex reports the position of the opening bracket through the
diagnostic's native position. Named classes and triggers keep the object-name
range; the Tooling rows carry no position.

Routes: anonymous Apex, named class, `@IsTest` class through the runner,
and trigger body.

    NATIVE invalid-type-sobject-soql N/anonymous/org.tsv:2-20 anonymous 50-68
    NATIVE invalid-type-sobject-soql N/anonymous/org.tsv:21-39 anonymous 50-68 (List<SObject> target)
    NATIVE invalid-type-sobject-soql N/anonymous/org.tsv:40-58 anonymous 50-68 (X__Share)
    NATIVE invalid-type-sobject-soql N/anonymous/org.tsv:59-77 anonymous 50-68 (bracket on line 2)
    NATIVE invalid-type-sobject-soql N/named/org.tsv:2-9 named-class 50,66,67,68
    NATIVE invalid-type-sobject-soql N/named/org.tsv:14-17 trigger 50,66,67,68

Controls: a declared `Widget__c` and `Widget__Share` compile on every route.

    NATIVE declared-object N/anonymous/org.tsv:78-96 anonymous 50-68
    NATIVE declared-object N/named/org.tsv:10-13 named-class 50,66,67,68
    NATIVE declared-object N/named/org.tsv:18-21 trigger 50,66,67,68
    NATIVE dynamic-soql N/anonymous/org.tsv:101-104 anonymous 50,66,67,68

`N/anonymous/positions.tsv` holds the line and column of each failing
anonymous row, from the raw `sf apex run` result. The Tooling route returns
no position.

## Not modeled

- `Schema.Ghost__c.SObjectType` fails natively with
  `Variable does not exist: Schema.Ghost__c` (N/anonymous/org.tsv:97-100).
  That is a separate behavior. Glade still compiles it.
- `List<Ghost__c> rows = [SELECT Id FROM Ghost__c]` keeps the declaration
  error `Invalid type: Ghost__c`. No row shows the full native list.
- Namespaced names, `__e`, `__mdt`, unsuffixed names, subqueries, APIs
  below 50.0 and projects without object metadata keep the earlier result.
- A root `FROM` that starts a new line has no row and keeps the earlier
  result.
- Feature-gated standard objects (Network, Quote, Survey) and custom change
  events already follow their own rows: `standard_object_shape_compile` and
  `g2p_compiler`.

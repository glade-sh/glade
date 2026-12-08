# Typed list copy from an injected selector

The [fixture directory](../../../internal/apextest/testdata/conformance/selector_typed_list_copy/) contains the probe and native rows.

Salesforce ran the four named SelectorCopyTest methods on 2026-11-30 at
16:23 UTC. The tests used a fresh, unnamespaced Developer scratch org with
the checked-in scratch definition, standard Contact, and no persisted test
records or field-set metadata. The selector registered its return against a
null FieldSet and a synthetic Account Id. It checked both arguments on each
call. No query or projection ran.

The class was deployed at source APIs 62.0, 67.0 and 68.0. The native class
name had the API major appended so all three could be deployed together.
Each class ran with the matching API via
`sf apex run test --class-names <class> --synchronous --api-version <api>`.
The final deliberate assertion carried each row back to the caller after the
empty-list assertions had run.

The fields following `OBS|` in org.tsv are call count, FieldSet match, Id
match, returned value's `instanceof List<Contact>` result (or null), indexed
return contents, foreach on the return, indexed copy contents, and foreach on
the copy. Each collection observation records its count and elements in order.
A null return raised a NullPointerException on direct iteration and produced
an empty list on copy. An explicit null element was visited once in both lists.

The constructor control used constructor/copy.apex verbatim as the body of a
named test and via `sf apex run --file copy.apex --api-version <api>`.
The two routes used the same three API versions. Their six rows in
constructor/org.tsv record sizes for typed null record, string and nested list
copies, the size of a brace literal containing the typed null, and direct
foreach on a null list. The scratch org was deleted and its ScratchOrgInfo
status verified as Deleted.

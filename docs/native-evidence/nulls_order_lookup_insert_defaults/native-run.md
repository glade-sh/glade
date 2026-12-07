# Native lookup insert defaults

The recorded tests used `Schema.SObjectType.newSObject(null, loadDefaults)` at
Apex APIs 62.0 and 67.0. Both Execute Anonymous and saved tests insert a single
record and a one-record list for Order and FinanceTransaction. See `org.tsv`
for the field value, precedence against missing required inputs, and the
denied field on the saved default-mode insert. The empty and loaded inputs
have separate rows.

- [Captured rows](../../../internal/apextest/testdata/conformance/nulls_order_lookup_insert_defaults/org.tsv)

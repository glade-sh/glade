# Email to a Contact Id recipient

Chunk 09 holds the `C126Test.observe` case `C126EMAIL_007` at API 50.0
through 68.0. Exact replay compared 19 keys, fixed zero, and left 19 open.
No code changed.

The test inserts a Contact and sends an email with that Contact's Id as a
`toAddresses` entry. Native and Glade both return one failed result with
`INVALID_ID_FIELD`, "ID is invalid or you do not have access to the record.",
a null `targetObjectId`, and `fields` holding `toAddresses` and the inserted
Id. The only difference is that Id. Native assigns a new `003` Id on every
run (19 different values, one per API). Glade reports the Id it assigned to
the inserted Contact. With the `003` Id masked, all 19 rows match.

This is record identity, not behavior. The comparator compares raw output,
so these keys stay open.

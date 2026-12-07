# Email to a Contact Id recipient, exception transport

Chunk 06 holds the version probe for case `C126EMAIL_007` at API 50.0
through 68.0. It carries the result through a custom exception message.
Exact replay compared 19 keys, fixed zero, and left 19 open. No code changed.

The probe inserts a Contact and sends an email with that Contact's Id in
`toAddresses`. Native and Glade both report one failed result with
`INVALID_ID_FIELD`, the same message, a null `targetObjectId`, and `fields`
holding `toAddresses` and the inserted Id. Only the Id differs. Native assigns
a new `003` Id on every run (19 different values). Glade reports the Id of
the Contact it inserted. With the `003` Id masked, all 19 rows match.

This is record identity, not behavior. The comparator compares raw output,
so these keys stay open. The chunk 09 test route shows the same result (see
email-id-recipient.md).

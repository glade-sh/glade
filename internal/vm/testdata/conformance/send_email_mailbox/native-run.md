# Messaging recipient validation and batch rollback

Captured on 2026-12-01 between 20:08 and 20:15 UTC in Developer scratch orgs. Anonymous probes selected the source API version. Saved probes ran in static methods of synthetic `@IsTest` classes deployed at the indicated API version.

The case key consists of the API version, route, recipient field and case name. The `assignment` and `send` columns in `cases.tsv` supply the two Apex expressions used by the replay. Each case constructs a fresh `Messaging.SingleEmailMessage m` with a unique subject and a plain text body. For the two-message cases, `first` is a separate message addressed to `first@example.invalid` with its own subject and body.

- **Recipient lists.** APIs 62.0, 66.0, 67.0 and 68.0 cover To, Cc and Bcc. Each partial send contains one message. Its selected recipient field has two entries, the sample mailbox and `second@example.invalid`. All other recipient fields are unset, including To in the Cc and Bcc cases. The probe records the result status and counts `EmailMessageRelation` records matching the unique message subject and the selected relation type. The comment form returns success and two relations. Both quoted display names return `INVALID_EMAIL_ADDRESS` and zero relations.
- **Single short mailbox.** At API 67.0 the To list contains only the quoted display name and mailbox. The partial result records the error status, message and field count. The probe counts sent messages by subject.
- **Atomic send.** At API 67.0 the ordinary first message precedes either an oversized quoted display name or a 257-character plain address. Apex catches the exception and queries the two message subjects. The quoted form reports `INVALID_EMAIL_ADDRESS` and the plain form reports `STRING_TOO_LONG` on `RelationAddress`. The stored message count is zero for both cases.

The count column in the role grid records relations. In the single short and atomic cases it records messages. The replay also checks Glade's capture count and relation cleanup after failed sends. The role grid's earliest measured API version is 62.0.

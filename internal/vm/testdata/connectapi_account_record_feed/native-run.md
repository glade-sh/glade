# Internal Account record feed

Captured November 29, 2026 (UTC) in a Developer scratch org created with
Chatter enabled. The stock Account object accepted posts. Each of the 19
source APIs from 50.0 through 68.0 ran the post and read as two
execute-anonymous transactions. The scripts create their own Accounts and use
synthetic text. The capture recorded eight results per API. Cleanup confirmed
that no synthetic Account remained.

The replay replaces `@API@` in record names and text, spells the synthetic
missing Account ID as an expression, and decodes the log's HTML entities.
It compares the recorded output markers without storing actual org,
user, Account or post IDs.

`restricted-access.tsv` records four results per API version from 50.0 through
68.0. An authenticated scratch-org user with access to the probe controller
and without Account read permission ran the probe against an existing
synthetic Account and post. Account describe returned false for read access.
Feed read, post, and comment calls raised `System.NoAccessException`. The
seeded post remained the only post and had no comments. The synthetic records
and probe metadata were removed, and the temporary user was deactivated.

`overloads-calls.tsv` records nine observations per API version from 50.0
through 68.0. It covers posting plain text with the four-argument overload,
looking up the post by its 15-character ID, and reading comments with the
two-argument overload. It also records the errors for deleted and malformed
identifiers. `overloads-inputs.tsv` records four input validation observations
each at API 50.0 and 68.0. Both captures roll back their synthetic records.

`overloads-record-types.tsv` records four observations per API version from
50.0 through 68.0. It exercises both post overloads, feed and post lookup,
comment creation, and comment lookup on Case and Opportunity records. The
capture rolls back its records.

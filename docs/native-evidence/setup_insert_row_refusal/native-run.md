# Partial-insert relationship, duplicate and retry captures

Captured on 2026-11-26 in a disposable Developer scratch org. The project was
deployed at 62.0 and 67.0. Anonymous Apex used the corresponding HTTP API, and
saved tests ran at their deployed API. Each route produced the same observation
at both versions. The anonymous observations used a final assertion to expose
the result in the CLI response and roll back the transaction.

Assign the `PIReviewKey` permission set to the scratch user after deployment.
The Contact rule blocks exact matches on Email for surnames with the `PIBlock`
prefix. The native rule used startsWith. The fixture uses contains, which
selects the same three Contacts. A second Developer scratch org disabled the
standard Contact duplicate rule.
The same four rows identified the custom blocking rule by its alert text.
Both scratch orgs were deleted after the captures.

The supported external ID stays on the Account when its after-insert trigger
renames it. The Name-keyed variant was recaptured in a disposable Developer
scratch org at API 62.0, 67.0 and 68.0 in a saved test and through Execute
Anonymous. The Account saved and its trigger renamed it. The setup row was
refused, and the Contact returned INVALID_FIELD with an empty field list.
The Name key is neither an external ID nor an indexed relationship key.

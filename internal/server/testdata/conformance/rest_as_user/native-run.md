# REST as the signed-in user

On 2026-12-26 the same requests ran against two Developer scratch orgs from
different Dev Hubs. The 80 observations in each org matched after replacing
record references with their roles. Both orgs were deleted after capture.

Deploy the included metadata. Assign EntryAdmin to the administrator. Create
a Standard User, then insert the two private entries described in RUN-FACTS.txt
as the administrator. Use the reader's session to run the request sequences in
`signedInFixture.observe` at 62.0 and 68.0. Change the reader's profile to
RestrictedReader, verify the new profile and repeat both sequences. Each
sequence uses the same two records. The successful update writes the same
value. The hidden record survives both write requests.

The search result for the other user's record was empty in both orgs.
There was no indexing readiness control. Positive search, page ownership,
local adapters and the boundary cases outside org.tsv are local tests.

# REST query locator retention

The capture ended during setup in one fresh Developer scratch org. The seed
attempted to create 2,001 synthetic Accounts, named `Account 0001` through
`Account 2001`, via API 67.0 Composite sObject Collections in all-or-none
batches of up to 200. The runner required HTTP 200, one result per input and
success for every record. A batch failed that check. The runner did not retain
its status or body, so the failing condition and Salesforce diagnostic are
unknown.

At APIs 62.0, 64.0 and 67.0, zero of the two planned repetitions reached the
query route for any case, including the controls. The INCONCLUSIVE entries in
`org.tsv` record this setup outcome. There are no observed query statuses,
response headers, bodies, error codes or messages for these entries.

## Planned requests

Each repetition starts with a fresh REST GET to the case's API version.
The target query selects `Name` from `Account` where `Name LIKE 'Account %'`,
ordered by `Name`. With 2,001 matching records and the default batch size,
the returned continuation URL should address the terminal page. The cases in
`cases.tsv` exercise the control, malformed URL, immediate terminal replay,
and retrieval after opening or completing 33 other distinct cursors.

Each other cursor uses the same query with `LIMIT 201` and the request
header `Sforce-Query-Options: batchSize=200`. The pressure cases check distinct
locator IDs. The count of 33 crosses Glade's 32-slot completed-cursor cache.
A successful native replay under these conditions would establish retention
at that count. For the terminal response, the intended evidence includes
the HTTP status, Content-Type, and JSON body, including any error details.
Salesforce-generated record and locator IDs are volatile. Date, request
identifiers and API-usage counters vary per request.

## Scratch org lifecycle

The Dev Hub recorded creation at 2026-12-01 21:13:49 UTC. The cleanup guard
ran on the seed failure. At 21:14:16 UTC the job verified
`ScratchOrgInfo.Status = Deleted` and zero matching `ActiveScratchOrg` rows.
An independent follow-up Dev Hub query confirmed both results. There was no
evidence of an edition, feature or license prerequisite for a second org.

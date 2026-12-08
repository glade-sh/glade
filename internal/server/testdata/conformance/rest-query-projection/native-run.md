# REST query projection and pagination

Captured on 2026-11-26 in Developer scratch orgs using authenticated Salesforce CLI REST requests with Content-Type application/json. The seed inserted Account Query regression with Industry Technology and Contact Query regression linked to it. The org also had one default Account with no Industry. For the locator cases a deployed text-name Neighbor__c object contained Record 0000 through Record 2000.

The grouped query and two relationship reproductions ran at API 62.0 through 68.0. The custom-object query and its returned continuation ran at API 62.0 through 64.0. The ordinary alias and the identity alias alongside a parent field were recaptured at API 65.0 and 68.0. The parent is null when a projected expression replaces its Id with Technology. The ordinary alias returns Technology on the hydrated parent.

The oracle replaces record IDs with @account and @contact and summarizes locator pages without storing locator tokens.

A follow-up Developer scratch capture ran the explicit `expr0` label alias with and without GROUP BY at APIs 65.0–68.0 on both query routes. Salesforce returns HTTP 400 and reserves the lowercase `expr` prefix, including aliases with a nonnumeric suffix. API 67.0 controls accepted `EXPR0` and `xexpr0`.

The same follow-up capture seeded Account Glade REST projection probe with Industry Technology and a linked Contact. At APIs 65.0–68.0 on both query routes, the attributes alias returns two members named attributes on Account. The metadata object precedes the selected label. The oracle retains both raw JSON members. The ordinary industryLabel alias keeps a single metadata member.

A Developer scratch org capture compared `UserType = 'AutomatedProcess'` and
`UserType IN ('AutomatedProcess')` on both direct REST query routes at APIs
65.0–68.0. Both forms returned the same two platform users for the profile
and UserType projections. The name filter, OR filter, and unfiltered query
also returned both users. The oracle keeps only these two rows from the
unfiltered result and replaces their IDs with @automated and @datacom.

A Developer scratch org seeded an Account with Industry Technology and ran
`SELECT toLabel(Industry) n, COUNT(Id) n FROM Account` on `query` and
`queryAll` at API 67.0. In both responses, the aggregate row contained a
single `n` member with `"Technology"`. Salesforce omitted `expr0`.

A follow-up Developer scratch capture reran R5G3-38, R5G3-39, R5G3-40,
R5G3-41, and R5G3-43 through the Salesforce CLI. It seeded 4,001 Accounts
named Glade pagination 0000 through 4000 and one Contact linked to the
first Account. The older query routes returned Contact parent fields and
the Account semi-join. One Account locator was issued at 62.0 and followed
at 63.0 and 64.0, with the request version in the continuation and record
URLs. Replaying the terminal request returned the same body. Deliberately
malformed and nonexistent locators returned distinct HTTP 400 details.
At APIs 65.0–68.0, the queryAll continuation route returned a query next URL.

A second scratch org seeded 620 of the same Accounts to finish both header
cases and the header controls. Both API 67.0 query routes returned 260 rows
with the header. A continuation without the header returned 360 rows.
A continuation with its own batchSize=200 header returned 200 rows and a
new URL. The oracle records the route portion of next URLs and the first
and last record names, without storing issued locator tokens.

On 2026-11-30, a Developer scratch org with Sites and Communities enabled,
Networks disabled, and no Site or Network metadata returned zero Site rows.
The two Account names in the count queries matched two records. At APIs 62.0
and 67.0, both query and queryAll returned bare COUNT() in totalSize with an
empty records array. COUNT(Id) returned one AggregateResult with expr0.

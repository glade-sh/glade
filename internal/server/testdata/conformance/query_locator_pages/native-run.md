# Following query locators

On 2026-12-26, two fresh Developer scratch orgs without sample data each
received 420 classes and 420 accounts named GladeLoc0001 through GladeLoc0420.
One Salesforce CLI session per org sent authenticated JSON GET requests with
the Sforce-Query-Options batchSize header on each page.

For each source and destination, open the source query in cases.tsv. Take
the last component of nextRecordsUrl and GET it on the destination. Follow
the returned URL, then GET the terminal URL again. Repeat with the original
token at the other API. Each org gave the same 240 responses. org.tsv folds
identical runs together. Paths omit the final ID or token. Successful chains
returned names 0001–0200, 0201–0400, 0401–0420 and 0401–0420 in order.
The continuation envelopes had done, records, totalSize and, until done,
nextRecordsUrl. Rejections preserve the entire error code and message.

For retention.tsv, open the shorter query repeatedly. In the open run,
leave all pages outstanding. In the completed run, finish each query before
opening another. Count distinct next URLs and request the first one.
The oldest page returned the last account in both runs. No eviction was
observed. Neither run measured elapsed-time expiry.

[API Query Cursor Limits](https://developer.salesforce.com/docs/platform/salesforce-app-limits-cheatsheet/guide/salesforce-app-limits-platform-apicursors.html)
specifies two days of availability and explains that removal of the open
cursor limit applies to every version.

For shared.tsv, open SELECT Id FROM the indicated object ORDER BY Id LIMIT
201 with the same header. Use both query and queryAll. Try the same token
on Tooling and then REST, at both target versions. Contact used 201 new
rows. ApexClass used the deployed classes. For cross_version.tsv, omit the
header on continuation, then replay at the original API twice. Both replays
also returned one row. An unfiltered EntityDefinition opener instead
returned EXCEEDED_ID_LIMIT, so no virtual schema page was observed.

For each API 50–68, intersect queryable names in GET sobjects/ with those
in GET tooling/sobjects/. shared_types.tsv records the first shared API.
Every name remained in both inventories through 68.0. The inventories
agreed across the two orgs. They describe the Developer edition used here.

Both scratch orgs were deleted. For each, the Dev Hub returned Deleted
and zero active scratch org matches. CLI lookup also failed after deletion.

For headerless.tsv, open SELECT Name FROM Account ORDER BY Name with
batchSize=200. These runs also included the existing account. Request
the next page without the header at the indicated target API and twice
at the original API. All three returned 221 records and done=true.

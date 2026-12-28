# Apex query handles

On 2026-12-26 two fresh Developer scratch orgs each held 420 synthetic
accounts named GladeLoc0001 through GladeLoc0420. The CLI connection sent
each source in cases.tsv to Tooling executeAnonymous at the row API. Each
body ran in its own synchronous transaction. The final assertion records
the number of handles, rows read from the oldest handle, SOQL count and,
where requested, query locator rows. A governor failure replaces the
assertion. The exception messages agreed in both orgs.

Both scratch orgs were deleted. For each, the Dev Hub returned Deleted
and zero active scratch org matches. CLI lookup also failed after deletion.

Native provenance for `internal/vm/testdata/conformance/org_limits_keys`.

Salesforce Developer scratch org (campaign Dev Hub pool, Developer
edition, no features), capture date 2026-11-23 UTC, sf
@salesforce/cli/2.159.7; the org was deleted and verified gone after the
run (RUN-FACTS.txt in the fixture).

Route: anonymous Apex at API 62.0, 67.0 and 68.0, one fresh org, one
read-only case per API. The case dumps the complete `System.OrgLimits`
map — every key name with its native limit cap, sorted — as
`OLK|keys=<n>|caps=Name=Value,...`.

Native rows (byte-identical at all three versions):

- the map holds exactly 75 keys, from `AnalyticsExternalDataSizeMB` to
  `StreamingApiConcurrentClients`;
- notable caps: `DailyApiRequests=5000000`, `DailyAsyncApexExecutions=
  250000`, `DailyBulkApiBatches=15000`, `DataStorageMB=500`,
  `FileStorageMB=50`, `HourlyDashboardStatuses=999999999`,
  `MassEmail=10`, `SingleEmail=15`;
- neither elastic async key (`DailyAsyncApexElasticExecutions`,
  `DailyAsyncApexProcessed`) is listed, matching the
  apex_release_gates rows that pinned their absence at 66.0/67.0;
- no concurrent long-running Apex requests key, matching round 2's
  org-limits-concurrent rows (75 keys at 62.0/63.0, same conclusion).

The rows establish the 75-key map for the captured anonymous calls.
The separate `orglimits-versioned-keys/org.tsv` capture records the
key counts across APIs 50.0–68.0 and provides the version boundaries.
Glade retains the existing transaction counters for the values in the
used column. Native org-wide used values were outside the capture.

Fresh 30-day Developer scratch org on a campaign Dev Hub, deleted after capture and deletion verified. Captured 2026-11-13 UTC with ApexUserModeWithPermset enabled. Synthetic Account text fields and a permission set granting only Probe_A__c were deployed. API 62.0, 67.0 and 68.0 class versions; @IsTest runner route. Assertion messages record observations. Scoped tests run as a Standard User with the permission set supplied as scope; administrator tests run without runAs. Anonymous execution could not access the ungranted field and is not an outcome for DML.

## Administrator partial inserts across class API versions

The native grid ran the six named administrator tests from the standard custom field scoped fixture at class APIs 50.0–61.0 and 63.0–66.0. The manifest class bodies, Account field definitions and permission set are byte-identical to the fixture. The fixture’s `org.tsv` contains the original native observations at 62.0, 67.0 and 68.0, including the scoped field-grant control.

The rows in the fixture’s `admin_partial/org.tsv` preserve the status, exception type and complete assertion message from the `native` field at revision `5c5dde830e4d1d12ff5f9bb42af1484f826b1e01`, under `grid-retriage-int6/chunks/`. The matching `oracle-root/manifest-chunk-*.jsonl` files identify the class and method for each probe.

| Entry | Source | Lines |
| --- | --- | --- |
| Probe62.adminPartial | chunk-01.jsonl | 3199–3214 |
| Probe62.adminScoped | chunk-06.jsonl | 3026–3041 |
| Probe67.adminPartial | chunk-01.jsonl | 2838–2853 |
| Probe67.adminScoped | chunk-11.jsonl | 2830–2845 |
| Probe68.adminPartial | chunk-11.jsonl | 3105–3120 |
| Probe68.adminScoped | chunk-08.jsonl | 2636–2651 |

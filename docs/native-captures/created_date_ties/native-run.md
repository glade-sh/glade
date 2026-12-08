# CreatedDate ordering at API 56.0

The retained Salesforce Apex test result for `CedarRenewalProbeTest.observeRows` is in `internal/apextest/testdata/conformance/created_date_ties/native/api56/observeRows.json`. The method reports its observations through a deliberate assertion failure.

The source record is commit `5c5dde830e4d1d12ff5f9bb42af1484f826b1e01`, `grid-retriage-int6/chunks/chunk-03.jsonl:2013`, field `native`. The entry at `grid-retriage-int6/oracle-root/manifest-chunk-03.jsonl:119` links that result to the test class. The captured class and the fixture's `sources/CedarRenewalProbeTest.cls` have the same Git blob `c74dff13d6b4e09b6e40341fb6c8515e5335283b`.

The two separate inserts had distinct CreatedDate values. Descending order selected the renewal Contact, whose parent had two Tasks. After the test explicitly set equal CreatedDate values, the query selected the original Contact, whose parent had zero Tasks. This retained row records one run. The same probe observed distinct natural timestamps at API 62.0 and equal natural timestamps at API 67.0.

On the release-gate base, the unchanged API 56.0 fixture tied the two natural timestamps in Glade. Its ten observations matched the API 67.0 tied capture. In a temporary copy of the API 56.0 class, immediately before the natural query, the replay set the earlier Contact's CreatedDate to 2003-04-05 06:07:08 UTC and the later Contact's to 06:07:09 UTC with `Test.setCreatedDate`. The resulting assertion matched the complete message in `observeRows.json`, including the subsequent equal-date control and the explicit renewal counts.

On 2026-12-02, six consecutive Salesforce runs of the unchanged class at API 56.0 returned both outcomes. Five tied and selected the original Contact. One crossed a timestamp boundary and selected the renewal Contact. The ten-field observations are in `internal/apextest/testdata/conformance/created_date_ties/native/api56/repeats.tsv`.

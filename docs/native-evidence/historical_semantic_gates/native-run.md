# Historical semantic probes

The synthetic sources and `cases.tsv` were captured on 2026-11-24 with
Salesforce CLI 2.159.7 on a fresh 30-day Developer scratch org. The capture
harness was invoked through a wrapper requesting 30 days; the create response
confirmed the duration. The org was deleted and verified gone. Identifiers are
omitted.

The `readonly` rows reject at 48.0 and compile at 49.0. The own-static-getter
`getter` rows compile at 24.0 and 41.0 and reject at 42.0 and 67.0. The
`privateoverride` rows compile at 44.0 and 45.0. Their test drivers deliberately
fail an assertion to mark that execution reached them; the getter driver also
reads the property. Control classes compiled and executed at each listed API.

The `interface` source is rejected as a syntax error at both 49.0 and 50.0;
these rows cannot establish whether either semantic annotation rule would
accept a syntactically valid program. Successful classes' API versions were
queried from the org; rejected class versions are those submitted in metadata.

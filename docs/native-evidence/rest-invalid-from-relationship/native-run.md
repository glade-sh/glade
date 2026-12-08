# REST FROM relationship validation

On 2026-11-25 a Developer scratch org returned the full JSON error for
the query in [query.soql](../../../internal/server/testdata/conformance/rest-api-window/invalid-from-relationship/query.soql) at every REST API from 50.0 through 68.0.
Requests used GET with `Content-Type: application/json`. The scratch org
was deleted. See [org.tsv](../../../internal/server/testdata/conformance/rest-api-window/invalid-from-relationship/org.tsv) for the captured replies.

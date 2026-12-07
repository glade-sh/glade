# Lookahead replacement in anonymous Apex

The capture ran from 2026-12-01T21:15:29Z through 2026-12-01T21:20:14Z UTC on one fresh, one-day Developer Edition scratch org. Each pass ran all 72 method, input, pattern and replacement combinations plus a known-good literal Matcher control at API 62.0 and API 67.0. Each of the 292 observations came from its own Tooling REST GET to `/services/data/v{api}/tooling/executeAnonymous/`. The second pass repeated the entire matrix. All observations agreed between passes and across versions.

The `source` column in [cases.tsv](cases.tsv) contains the Apex sent as the URL-encoded `anonymousBody` parameter. Each request appended a comment identifying its pass (`// pass 1` or `// pass 2`) and used `Accept: application/json` and `Cache-Control: no-cache`. The input named `pair-lf` consists of U+1F600 followed by U+000A. Each Matcher expression creates a fresh Matcher. The literal control replaces `b` in `abc` with a dash and returned `[97,45,99]` on all four executions.

Each probe serialized the returned string's UTF-16 code units. A deliberate final assertion carried those units in the response's `exceptionMessage`. A replacement exception would have carried its type and message. Every recorded request returned HTTP 200 with `compiled=true` and reached the final assertion, which accounts for `success=false`. An initial transport attempt returned HTTP 401 before Apex execution. The authenticated Salesforce CLI issued all recorded requests on the same org.

[org.tsv](org.tsv) retains the status, content type, cache policy, API usage header and complete JSON response body per execution. JSON object keys and whitespace are normalized. API usage counts are volatile. Dates, cookies, trace and request identifiers, network routing and timing headers were omitted. The response bodies contained no org identifiers or credentials.

Before provisioning, the Dev Hub had no active scratch org with the unique requested signup name. After provisioning it had exactly one. Cleanup targeted that scratch org, and a separate Dev Hub `ActiveScratchOrg` query verified that it was gone.

## API 50.0 through 68.0

From 2026-12-01T21:56:46Z through 2026-12-01T21:58:02Z, one fresh, one-day Developer Edition scratch org ran all 73 cases at each integer API version from 50.0 through 68.0. Each pass issued 1,387 separate Tooling REST GET requests. The second pass began after the first completed. Both used the Apex source in `cases.tsv`, the pass comments and the request headers described above.

Rows 294–3067 of `org.tsv` contain the 2,774 new responses in pass, version and case order. Each request returned HTTP 200, compiled and reached the observation assertion. Every case returned the same UTF-16 code units in both passes at all 19 versions. The literal control returned `[97,45,99]` in all 38 executions. The original observations at 62.0 and 67.0 also agree.

The capture kept the same three response headers and normalized JSON body as the original run. A Dev Hub query confirmed the unique signup was absent before creation and matched the new scratch org before capture. After deletion, a separate query verified that the signup had no active scratch org.

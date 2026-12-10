# Tooling executeAnonymous GET with an absent or empty body parameter

**Original attempt inconclusive at APIs 60.0 through 68.0.** Salesforce authentication rejected every request before Tooling could compile the source. Even the known-good assertion returned HTTP 401. These rows document the failed capture. They cannot establish the endpoint's response or support changing a Glade expectation.

One fresh Developer scratch org received two independent passes on 2026-12-01 between 21:39:04 and 21:39:14 UTC. Each pass sent four separate GET requests at each API version. The first omitted the query entirely. The second sent `?anonymousBody=`. The third supplied a trivial assignment. The fourth supplied a known-good assertion. Each pass also sent one v63.0 POST with the assignment in a JSON body. All requests used `Accept: application/json`. The POST used `Content-Type: application/json`.

All 74 responses had content type `application/json;charset=UTF-8` and the exact body below.

```json
[{"message":"INVALID_AUTH_HEADER","errorCode":"INVALID_AUTH_HEADER"}]
```

The installed CLI returns a redaction message in the access-token field of its org display output. The HTTP client used that value as its bearer credential. The missing prerequisite was an authenticated HTTP request to the scratch org. The cleanup guard ran before the failed controls were checked. A subsequent Dev Hub query confirmed zero active scratch orgs matching the unique signup identity.

In the TSV files, `\N` denotes an absent request body or header. The response body needed no substitutions. Each observation records the status, Content-Type, Allow and body. The authentication layer also sent WWW-Authenticate. Its value was not retained. Capture times, response dates, request identifiers, cookies and proxy timings are request-specific. Only the capture times are included.

## Authenticated rerun at APIs 50.0–68.0

The authenticated rerun appends the `auth.*` rows to both tables. One fresh
Developer scratch org received two independent passes using the same four GET
inputs and the existing JSON POST input at every API. The Salesforce CLI made
the authenticated REST requests. The Dev Hub verified scratch org deletion.

At every API, an absent parameter and an empty parameter both returned HTTP
200 with `compiled: false` and `Unexpected token '<EOF>'.` at line 1,
column 1. The assignment and assertion controls both compiled and succeeded.
The JSON POST returned HTTP 405 with `METHOD_NOT_ALLOWED` and
`Allow: HEAD,GET`. A second Developer scratch org received the same two independent passes at
all 19 API versions. The Dev Hub verified deletion after that rerun. The
same case definitions identify the requests and repeats 3 and 4 identify
the 190 new observations. All four authenticated passes agreed on status,
Content-Type, Allow and JSON for every case. Glade matches all 304 GET
observations. [RUN-FACTS.txt](RUN-FACTS.txt)

Direct JSON POST method parity remains open. All 76 authenticated
`auth.*.post` observations returned HTTP 405, `METHOD_NOT_ALLOWED`, and
`Allow: HEAD,GET` for the JSON request body
`{"anonymousBody":"Integer value = 1;"}`. Glade returns HTTP 200 at API 60.0
and APIs 65.0–68.0, and HTTP 404 at APIs 50.0–59.0 and 61.0–64.0.
`TestToolingExecuteAnonymousAndCompositeSObjects` requires direct JSON POST
execution in the local window.
[Native responses](org.tsv) · [Server tests](../../../server_test.go)

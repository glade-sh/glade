---
pageType: reference
canonicalTask: /guide/workflows/local-data
---

# Run local Salesforce API routes

`glade server` starts local Salesforce-style HTTP routes backed by the same runtime used by the CLI. Use it for local integration tests, tools, and development loops that need REST-style org behavior without a live Salesforce org.

Checked HTTP endpoint versions are 60.0, 65.0, 66.0, 67.0, and 68.0; the
default is 65.0. These are independent of the supported window:
Apex 62.0-68.0, LWC and Visualforce 59.0-67.0. Execute Anonymous accepts
source API 65.0, 66.0, 67.0, and 68.0.

## Seed, serve, request

This recipe uses the bundled `refinement-service` sample from the
[Quickstart](/guide/quickstart#sample-project). It runs from
`glade-sample/workspaces/default`, uses one database file, and ends with a real
response.

Save this fixture as `data/file-rows.json`. It holds one `Account` row:

```json
{
  "version": "glade.storage.v1",
  "objects": [
    {
      "name": "Account",
      "records": [
        {
          "id": "001000000000001",
          "fields": {
            "Name": { "kind": "string", "string": "Refine 01" },
            "AccountNumber": { "kind": "string", "string": "F-100" }
          }
        }
      ]
    }
  ]
}
```

Seed the database. `--db` names a database file you choose. This page uses
`.glade/refinement-local.sqlite`; a [local org](/guide/glade-orgs) made with
`glade org create` keeps its own file under `.glade/orgs/`. `db reset` clears
every row at that path, so use a disposable file:

```bash
glade db reset --db .glade/refinement-local.sqlite --project . --json
glade db seed --db .glade/refinement-local.sqlite --project . data/file-rows.json
```

`db seed` prints the database counts. The `Account` line reads `Account: 1`.

Start the server on the same file. It runs in the foreground, so use a second
terminal for the request:

```bash
glade server --project . --db .glade/refinement-local.sqlite --addr 127.0.0.1:8080
```

Send a query:

```bash
curl -s -H 'X-Glade-Client: 1' 'http://127.0.0.1:8080/services/data/v65.0/query?q=SELECT+Id,Name,AccountNumber+FROM+Account'
```

The response is one line of JSON. Formatted:

```json
{
  "done": true,
  "records": [
    {
      "AccountNumber": "F-100",
      "Id": "001000000000001",
      "Name": "Refine 01",
      "attributes": {
        "type": "Account",
        "url": "/services/data/v65.0/sobjects/Account/001000000000001"
      }
    }
  ],
  "totalSize": 1
}
```

Create a row, then count rows:

```bash
curl -s -H 'X-Glade-Client: 1' -H 'Content-Type: application/json' \
  -d '{"Name":"Refine 02","AccountNumber":"F-101"}' \
  http://127.0.0.1:8080/services/data/v65.0/sobjects/Account
curl -s -H 'X-Glade-Client: 1' 'http://127.0.0.1:8080/services/data/v65.0/limits/recordCount?sObjects=Account'
```

```json
{"errors":[],"id":"<new Account Id>","success":true}
{"sObjects":[{"name":"Account","count":2}]}
```

The `id` is a generated 15-character Account ID.

Stop the server with Ctrl-C. The new row is in the file, so
`glade db query --db .glade/refinement-local.sqlite --project . --json "SELECT Name FROM Account"`
returns both rows. A request without `X-Glade-Client`, an
`X-Glade-Capability` header or an `Authorization: Bearer` header gets HTTP 403.

Other start options:

```bash
glade server --addr 127.0.0.1:8080
glade server --project . --limit-mode strict
```

The first form serves an ephemeral in-memory org. The second uses strict
limit behavior for supported execute paths.

## Local identity

The default local Organization ID is `00D000000000mH2`. The seeded current user
is `005000000000001`, with time zone `America/Los_Angeles`; Automated Process
uses a separate non-counter ID and `UTC`. These are local fixtures, not hosted
org identities. Imported/configured identities are preserved where provided.
Set `org.domainUrl` in `glade.yml` for the canonical org origin returned by
`URL.getOrgDomainUrl()`. It is independent of the server bind address and
incoming request origin. See [configuration](/reference/config).

## REST routes

<!-- #region local-api-route-reference -->
The server exposes a Salesforce-style baseline for local work: API discovery,
object describe and CRUD-style record operations, SOQL query execution, limits
and record counts, source-backed Tooling metadata reads, virtual schema metadata
queries, Composite sObject inserts, Composite Batch and Tree local requests,
Composite Graph local requests over supported local subrequests,
Bulk API v2 simple scalar query job create/status/whole-result CSV routes,
layout/default-value metadata, metadata job status, and execute-anonymous routes
where supported by the runtime.

Check [what Glade runs locally](/guide/support-map) before relying on live auth,
Bulk API locator paging, Streaming, Pub/Sub, GraphQL, live metadata
deploy/retrieve, or Tooling APIs outside the checked local source/schema
metadata baseline.

| Area | Endpoint | Status |
| --- | --- | --- |
| API discovery | `/services/data/` | supported |
| Describe | `/services/data/vXX.X/sobjects/<Object>/describe` | supported baseline |
| Query | `/services/data/vXX.X/query?q=...` | supported baseline |
| SObject CRUD | `/services/data/vXX.X/sobjects/<Object>/<Id>` | supported baseline |
| Record counts | `/services/data/vXX.X/limits/recordCount?sObjects=Account,Contact` | supported baseline |
| Execute Anonymous | Tooling executeAnonymous route | supported where runtime supports code |
| SOAP Apex executeAnonymous | `/services/Soap/s/vXX.X/<OrgId>` | supported for `sf apex run` |
| Partner SOAP describe/upsert | `/services/Soap/u/vXX.X` | supported baseline for local data import tools |
| Tooling source metadata | Tooling `ApexClass`, `ApexTrigger`, `ApexPage`, `ApexComponent`, `StaticResource`, `CustomObject`, `CustomField`, `Layout`, `CompactLayout`, `RecordType`, and `ValidationRule` query/read paths | supported local baseline |
| Tooling schema metadata | Tooling `EntityDefinition`, `EntityParticle`, `FieldDefinition`, and `RelationshipDomain` query paths | supported local baseline |
| Composite sObject insert | `/services/data/vXX.X/composite/sobjects` | supported baseline |
| Composite Batch | `/services/data/vXX.X/composite/batch` | supported local subrequests |
| Composite Tree | `/services/data/vXX.X/composite/tree/<Object>` | supported local tree requests |
| Composite Graph | `/services/data/vXX.X/composite/graph` | supported local subrequests |
| Bulk API v1 ingest | `/services/async/vXX.X/job...` | supported insert/upsert CSV baseline |
| Bulk API v2 query | `/services/data/vXX.X/jobs/query` and `/results` | supported simple scalar local query whole-result CSV |
| Layout and default metadata | local layout/default-value REST routes | supported local metadata baseline |
| Metadata job status | local metadata job status routes | supported local status baseline |
| Glade reset endpoints | `/services/data/vXX.X/glade/reset` and scoped reset routes | supported local-only baseline |

Requests without browser origin metadata must send `X-Glade-Client: 1`,
`X-Glade-Capability`, or an `Authorization: Bearer` header. Salesforce CLI sends
a bearer header; plain clients such as curl can use the Glade client header.
Other starter requests:

```bash
curl -s -H 'X-Glade-Client: 1' http://127.0.0.1:8080/services/data/
curl -s -H 'X-Glade-Client: 1' http://127.0.0.1:8080/services/data/v65.0/sobjects/Account/describe
```

::: warning Local server only
The local API server does not implement full OAuth or production Salesforce
authentication. Do not expose it to untrusted networks unless an authenticating
reverse proxy stands in front of it.
:::

<!-- #endregion local-api-route-reference -->

::: tip Try it
Use the playground when you want the same local org ideas with a browser UI:
[Use the local Playground](/guide/playground).
:::

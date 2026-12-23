---
pageType: reference
canonicalTask: /guide/workflows/local-data
---

# Run local Salesforce API routes

`glade server` starts local Salesforce-style HTTP routes backed by the same runtime used by the CLI. Use it for local integration tests, tools, and development loops that need REST-style org behavior without a live Salesforce org.

Checked HTTP endpoint versions are 60.0, 65.0, 66.0, 67.0, and 68.0; the
default is 65.0. These are independent of the supported window:
Salesforce API 50.0-68.0 for Apex, LWC and Visualforce. Execute Anonymous admits
Tooling GET at API 38.0–68.0, Tooling POST at 65.0–68.0, and native Apex SOAP at 38.0–68.0. Legacy SOAP has its own routing rules.

## Seed, serve, request

This recipe uses the bundled `refinement-service` sample from the
[Examples guide](/guide/examples#refinement-service). It runs from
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

## Owner credentials

When a private listener starts, it prints `Owner credentials` followed by the
path to a private JSON file. Open its `origin` in a browser and sign in with
username `glade` and the file's `capability` as the password. For command-line
requests, define this helper in the second terminal after replacing the example
path with the one printed by the listener. The helper requires `jq` and sends
the capability through standard input to curl for the recorded origin.

```bash
GLADE_CREDENTIALS='/path/from/Owner credentials'
glade_curl() {
  local glade_route="$1"
  shift
  case "$glade_route" in /*) ;; *) return 2 ;; esac
  local glade_origin
  glade_origin="$(jq -er '.origin' "$GLADE_CREDENTIALS")" || return
  jq -er '"X-Glade-Capability: " + .capability' "$GLADE_CREDENTIALS" |
    curl --disable -fsS "$@" --no-location --noproxy '*' --header @- "${glade_origin}${glade_route}"
}
```

Use one listener's credentials with that listener. To send a query:

```bash
glade_curl '/services/data/v65.0/query?q=SELECT+Id,Name,AccountNumber+FROM+Account'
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
glade_curl /services/data/v65.0/sobjects/Account -H 'Content-Type: application/json' \
  -d '{"Name":"Refine 02","AccountNumber":"F-101"}'
glade_curl '/services/data/v65.0/limits/recordCount?sObjects=Account'
```

```json
{"errors":[],"id":"<new Account Id>","success":true}
{"sObjects":[{"name":"Account","count":2}]}
```

The `id` is a generated 15-character Account ID.

Stop the server with Ctrl-C. The new row is in the file, so
`glade db query --db .glade/refinement-local.sqlite --project . --json "SELECT Name FROM Account"`
returns both rows.

Other start options:

```bash
glade server --addr 127.0.0.1:8080
glade server --project . --limit-mode strict
```

The first form serves an ephemeral in-memory org. The second uses strict
limit behavior for supported execute paths.

## Preview an Apex Slack app

Run these commands from the Salesforce DX project that contains your
`slackapps/*.slackapp` and `viewdefinitions/*.view` sources.

```bash
glade test --project .
glade server --project . --addr 127.0.0.1:8080
```

Open [the Slack preview](http://127.0.0.1:8080/slack) and select **Continue**
if prompted. Select an app, choose a registered slash command and enter its
arguments, or post a test message. The preview lists global shortcuts
separately and offers message shortcuts on local messages. Select
**Open App Home** to run the app's registered Home event.

The Apex test harness and preview resolve the same project action and view
definitions. Apex tests can register client overrides with
`Slack.TestHarness.State.setBotClientMock`, `setAppClientMock`, or
`setUserClientMock`. During a dispatched callback, an override receives the
typed request and supplies the response. Clear one override with the matching
`clear*ClientMock` method or clear all overrides with `clearAllClientMocks`.
Each Apex test starts with its own harness state.

The preview supports modal forms, buttons, selection lists, context blocks,
Apex data providers, and message reactions. A bot can post, update, and
delete its own local messages, including messages rendered from a view.
Apex writes use the Glade org
served by `glade server`. Pass `--db` to keep those records after restarting the
server. Slack preview messages and views belong to the local browser session.
Slack OAuth, app installation and packaging, and hosted Slack delivery still
require the hosted services.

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

Private API requests use the owner capability or a token issued by that
listener. Salesforce CLI sends the issued token as a bearer token. Other
starter requests:

```bash
glade_curl /services/data/
glade_curl /services/data/v65.0/sobjects/Account/describe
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

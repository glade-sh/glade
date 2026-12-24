---
description: Run local Salesforce-style REST routes, endpoint versions, sign-in and the local Slack preview.
pageType: reference
canonicalTask: /guide/local-api-server
---

# Local API server

`glade server` serves Salesforce-style REST routes from your computer, on the same runtime as the CLI, for integration tests and tools that need an org-like API. It does not implement live OAuth, Streaming, Pub/Sub, GraphQL, or hosted metadata deploy and retrieve.

Endpoint versions are separate from Apex source and LWC API versions. The checked endpoint set is 60.0, 65.0, 66.0, 67.0, and 68.0 (default 65.0). A supported route is a local contract, not evidence that Salesforce was contacted or that every hosted API of that version exists here. Execute Anonymous admits Tooling GET at API 38.0–68.0, Tooling POST at 65.0–68.0, and native Apex SOAP at 38.0–68.0; legacy SOAP has its own routing rules. The other version ranges are in [Known limits](/guide/known-limitations#api-versions-are-separate-contracts).

## Seed, serve, request {#seed-serve-request}

In the [sample](/get-started#no-project-handy), save the `data/cases.json` file from [Work with local data](/guide/workflows/local-data#seed), then seed a database you can throw away (`db reset` clears every row at that path):

```bash
glade db reset --db .glade/api.sqlite
glade db seed --db .glade/api.sqlite data/cases.json
glade server --project . --db .glade/api.sqlite --addr 127.0.0.1:8080
```

The server runs in the foreground; stop it with Ctrl-C. It prints, among other lines:

```text
Address   http://127.0.0.1:8080
Database  .glade/api.sqlite
Project   .
Mode      local
Owner credentials  .../.glade-listener-auth/listener-1037028154.json
```

## Owner credentials {#owner-credentials}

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

Use one listener's credentials only with that listener.

To send a query from a second terminal:

```bash
glade_curl '/services/data/v65.0/query?q=SELECT+Id,Status+FROM+Case'
```

```json
{"done":true,"records":[{"Id":"500000000000001","Status":"New","attributes":{"type":"Case","url":"/services/data/v65.0/sobjects/Case/500000000000001"}}],"totalSize":1}
```

Create a row, then count rows:

```bash
glade_curl /services/data/v65.0/sobjects/Case -H 'Content-Type: application/json' -d '{"Status":"New"}'
glade_curl '/services/data/v65.0/limits/recordCount?sObjects=Case'
```

```json
{"errors":[],"id":"<new Case Id>","success":true}
{"sObjects":[{"name":"Case","count":2}]}
```

The new row is saved in the database file. Without `--db` and `--project`, `glade server --addr 127.0.0.1:8080` serves an empty in-memory org; `--limit-mode strict` applies strict limits to Apex run through the server.

## Routes {#routes}

The server exposes a Salesforce-style baseline for local work: API discovery,
object describe and CRUD-style record operations, SOQL query execution, limits
and record counts, source-backed Tooling metadata reads, virtual schema metadata
queries, Composite sObject inserts, Composite Batch and Tree local requests,
Composite Graph local requests over supported local subrequests,
Bulk API v2 simple scalar query job create/status/whole-result CSV routes,
layout/default-value metadata, metadata job status, and execute-anonymous routes
where supported by the runtime.

Check [what works](/what-works) before relying on live auth,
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

::: warning Local server only
The local API server does not implement full OAuth or production Salesforce
authentication. Do not expose it to untrusted networks unless an authenticating
reverse proxy stands in front of it.
:::

### Methods and paths {#methods-and-paths}

`{v}` is a version such as `v67.0`. Routes below were exercised against a
server started from a sample project.

| Method | Path | Result |
| --- | --- | --- |
| GET | `/services/data/` | Version list: 60.0, 65.0, 66.0, 67.0, 68.0. |
| GET | `/services/data/{v}/sobjects` | Object list with `name`, `label`, `keyPrefix`, `url`, `describe`. |
| GET | `/services/data/{v}/sobjects/<Object>/describe` | Describe payload. |
| POST | `/services/data/{v}/sobjects/<Object>` | Insert. `201` with `id`, `success`, `errors`. |
| GET | `/services/data/{v}/sobjects/<Object>/<Id>` | One record. |
| PATCH | `/services/data/{v}/sobjects/<Object>/<Id>` | Update. `204`, no body. |
| DELETE | `/services/data/{v}/sobjects/<Object>/<Id>` | Delete. `204`, no body. |
| GET | `/services/data/{v}/query?q=<SOQL>` | Query. `totalSize`, `done`, `records`. |
| GET | `/services/data/{v}/limits/recordCount?sObjects=Account` | Counts per object. |
| GET, POST | `/services/data/{v}/tooling/executeAnonymous` | Run anonymous Apex. See capability below. |
| GET | `/services/data/{v}/tooling/query?q=<SOQL>` | Source-backed Tooling query, such as `ApexClass`. |
| POST | `/services/data/{v}/composite` | Composite request over supported local subrequests. |
| POST | `/services/data/{v}/composite/batch` | Composite Batch. |
| POST | `/services/data/{v}/glade/reset` | Reset local data. Local only. |
| GET | `/services/data/{v}/glade/` | URLs for `state`, `inspect`, `fixture`, `reset`, `db-manager`. |

Other documented groups, such as Bulk API, SOAP, Composite Graph and Tree,
and layouts, are listed in the table above. A subrequest that the local
Composite orchestrator does not support returns a per-item
`UNSUPPORTED_FEATURE` with status `501`.

## Request headers and Execute Anonymous {#request-headers}

Private API requests send the owner capability in `X-Glade-Capability` or an
issued token in `Authorization: Bearer`. The browser can also use the
listener's [owner credentials](#owner-credentials).
When a private listener binds to a network address, use the value configured
in `GLADE_SERVER_CAPABILITY` or an issued token.

For `tooling/executeAnonymous`, pass the code as the `anonymousBody` query
parameter, or in a POST body as JSON `{"anonymousBody": "..."}` or as a form
field of the same name.

```bash
glade_curl /services/data/v67.0/tooling/executeAnonymous \
  -G --data-urlencode "anonymousBody=System.debug(1+1);"
```

```json
{"compiled":true,"success":true,"line":-1,"column":-1,"compileProblem":null,"exceptionMessage":null,"exceptionStackTrace":null,"logs":"2"}
```

A compile failure still returns HTTP `200`, with `compiled` and `success`
set to `false` and the message in `compileProblem`.

## Errors

Errors use the Salesforce shape: an array of `errorCode` and `message`.

| Status | Example |
| --- | --- |
| `400` | `[{"errorCode":"MALFORMED_QUERY","message":"soql: unknown object Nope__c"}]` |
| `404` | `[{"errorCode":"NOT_FOUND","message":"unknown object"}]` |
| `405` | `[{"errorCode":"METHOD_NOT_ALLOWED","message":"method not allowed"}]`, with an `Allow` header |
| `501` | `[{"errorCode":"UNSUPPORTED_FEATURE","message":"Search/SOSL is not implemented in the local server"}]` |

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

Use the [Playground](/guide/playground#playground) for the same local data with a browser UI, and [local orgs](/guide/glade-orgs) to use the `sf` CLI.

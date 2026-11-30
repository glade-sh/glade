---
pageType: reference
canonicalTask: /guide/workflows/local-data
---

# Local API routes

Use the route map and request examples below for the supported local HTTP
baseline. Endpoint versions are separate from Apex source and LWC API versions.

The checked endpoint set is 60.0, 65.0, 66.0, 67.0, and 68.0 (default 65.0).

That route version does not change an Apex project's source
default or an LWC bundle's metadata version. A supported route is a local
contract, not evidence that Salesforce was contacted or that every hosted API
under the same version is implemented.

Use this page when you need the local Salesforce-style HTTP route map.
The detailed guide carries the route groups and request examples.

## Start here

Start `glade server` when a local integration test or tool needs org-shaped HTTP.
Add `--project .` when source metadata matters.
Add `--db <path>` when the local data should persist.

The server covers a checked local baseline.
It does not implement live OAuth, Streaming, Pub/Sub, GraphQL, or hosted metadata deploy and retrieve.
Keep it on a trusted local interface unless a real auth layer stands in front.

## Methods and paths

`{v}` is a version such as `v67.0`. Routes below were exercised against a
server started from the bundled sample.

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
and layouts, are listed in the route map below. A subrequest that the local
Composite orchestrator does not support returns a per-item
`UNSUPPORTED_FEATURE` with status `501`.

## Request headers

A request without browser origin metadata must send `X-Glade-Client: 1`,
`X-Glade-Capability`, or an `Authorization: Bearer` header. Without one, the
server answers `403` with the text `capability required for requests without
origin metadata`.

`tooling/executeAnonymous` is stricter. `X-Glade-Client: 1` alone gets `403
capability required`. Start the server with the environment variable
`GLADE_SERVER_CAPABILITY` set and send the same value in `X-Glade-Capability`,
or send an issued bearer token. Pass the code as the `anonymousBody` query
parameter, or in a POST body as JSON `{"anonymousBody": "..."}` or as a form
field of the same name.

```bash
curl -s -H "X-Glade-Capability: $GLADE_SERVER_CAPABILITY" \
  -G --data-urlencode "anonymousBody=System.debug(1+1);" \
  http://127.0.0.1:8080/services/data/v67.0/tooling/executeAnonymous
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

## Route map and requests

<!--@include: ../guide/local-api-server.md#local-api-route-reference-->

## Detailed source

[Run local Salesforce API routes](/guide/local-api-server)

## Related workflows

- [Local org and data](/guide/modules#local-org-and-data)
- [Local data workflow](/guide/workflows/local-data)
- [Use Glade as an sf target](/guide/glade-orgs)

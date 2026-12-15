# Enterprise workflows

This page is the repository companion to [Enterprise workflows](https://glade.sh/guide/enterprise-workflows) on the site.

Glade can inspect a large Apex project, report architecture risk, find
conservative cruft candidates, and collect proof for branch changes without
waiting on an org.

The enterprise commands use local evidence. They do not claim full Salesforce
parity. None of them runs your tests. A report that passes is not a test
result; use `glade test` for that.

The git examples assume `origin/main` is your intended base ref and is available
locally. Substitute the correct existing ref for your repository before running
changed-test or refactor commands.

## Before you start

Run from the Salesforce DX project you want to assess. Confirm project
discovery with `glade doctor --project .`, and create the report directory
shown by each command before writing its artifact.

## Assessment

Generate a codebase assessment:

```bash
mkdir -p reports
glade report assess --project . --format html --out reports/glade-assessment.html --include-metadata --include-tests
```

The report includes inventory, top risk signals, trigger map, SOQL and DML counts,
async and callout indicators, fflib-style inventory, test health, findings, and
known limitations.

## Cruft and dead code

Scan for conservative delete, deprecate, review, and do-not-delete candidates:

```bash
mkdir -p reports
glade report cruft --project . --format html --out reports/glade-cruft.html
```

Global and public symbols are protected by default. A global package API is
not a safe-delete candidate. Dynamic Apex, string dispatch, custom metadata
routing, Aura, LWC, and invocable exposure lower confidence.

## Refactor proof

Collect proof for a branch change:

```bash
mkdir -p reports
glade report refactor-proof --project . --since origin/main --format html --out reports/glade-refactor-proof.html
```

The proof report records git diff, parse and semantic status, graph
impact, affected-test selection, optional trace summary, and public or global API
warnings.

By default, the proof report warns when it detects removed or changed lines
from an existing public or global Apex surface. Use `--fail-on-api-break`
when CI should fail on public or global API changes:

```bash
glade report refactor-proof --project . --since origin/main --fail-on-api-break --format json
```

## Graph and references

Build the project graph directly, inspect definitions and references, or plan a
safe rename:

```bash
glade inspect graph --project . --json
glade inspect definition --project . --symbol RefinementService
glade inspect references --project . --symbol RefinementService.createFileRow --json
glade refactor rename --project . --symbol RefinementService --to FileRefinementService --dry-run --json
```

Definition, reference, and rename commands use the same code-intelligence graph
as LSP definition, references, rename, hover, and completion.

## Runtime traces

Write local test traces:

```bash
mkdir -p reports
glade test --project . --class RefinementServiceTest --trace reports/glade-trace.json --json
```

Trace output uses Glade's Chrome trace-event document. The enterprise proof
report can summarize an existing trace with `--trace`.

## Service config validation

Validate service configuration, including ConnectApi fixture request definitions:

```bash
glade test --project . --services .glade/services.yml --json
```

Supported first-pass service config keys:

```yaml
version: 0
mode: strict
calloutFixtures: [../fixtures/callouts/pricing-success.json]
connectApiFixtures: [fixtures/connectapi/responses.json]
asyncDrain: true
asyncMaxDepth: 5
platformEventsOut: reports/platform-events.jsonl
```

Fixture paths resolve from the directory containing `services.yml`.
Create `reports/` before using `platformEventsOut: reports/platform-events.jsonl`.
`glade test --services` validates the configuration and fixture paths. It
does not install fixtures into Apex tests. Callout fixtures, async draining,
and platform event output in this file are validation-only.

## ConnectApi Fixtures in Local Browser Preview

Place `connectApiFixtures` in the project's `.glade/services.yml` to simulate
project controller calls in `glade dev lwc` and `glade dev vf`. Paths are relative
to the services file. A fixture file contains a nonempty JSON array:

```json
[
  {
    "id": "welcome-fr",
    "signature": "ConnectApi.ManagedContent.getManagedContentByContentKeys(String, List<String>, Integer, Integer, String, String, Boolean)",
    "args": [null, ["welcome"], 0, 10, "fr", "news", false],
    "result": {"items": [{"contentKey": "welcome", "title": "Bienvenue", "language": "fr"}]}
  }
]
```

Each fixture needs a unique identifier, the full Apex method signature, the
complete ordered argument array, and one outcome. Set `result` to the returned
object or use `"result": null` for a successful method that returns void. Use
`error` for a configured exception.
Explicit nulls and array order are significant. Object member order is ignored.
Populate prompt input DTOs with their field names and actual values, including
null defaults. See the [owned preview project](../testdata/local-tests/connectapi-service-fixtures)
for working Einstein and CMS examples.

The preview recognizes `EinsteinLLM.generateMessagesForPromptTemplate` with
`(String, ConnectApi.EinsteinPromptTemplateGenerationsInput)` or
`(String, String, ConnectApi.EinsteinPromptTemplateGenerationsInput)` and the
seven-argument `ManagedContent.getManagedContentByContentKeys` shown above.
These CMS delivery methods also accept fixtures.

| Method | Controller source API | Parameters | Result type in `ConnectApi` |
| --- | --- | --- | --- |
| `ManagedContent.getAllDeliveryChannels` | 50.0–61.0 | `(Integer, Integer)` | `ManagedContentChannelCollection` |
| `ManagedContentDelivery.getChannels` | 62.0–68.0 | `(Integer, Integer)` | `ManagedContentDeliveryChannelsRepresentation` |
| `ManagedContentDelivery.getManagedContentForChannel`, `getManagedContentForSite` | 54.0–68.0 | `(String, String, Boolean)`, `(String, String, String, Boolean)`, or `(String, String, String, Boolean, Integer, Boolean, Boolean)` | `ManagedContentDeliveryDocument` |

Use the `ConnectApi.` prefix in every fixture signature. For discovery,
`result.channels` can include `channelId` and `channelName` for
`getAllDeliveryChannels`, or `id` and `name` for `getChannels`. A delivery
fixture can include `result.contentBody` with the published field values used
by the controller. Exact arguments select the fixture for each page, language,
and overload. [Salesforce channel discovery reference](https://developer.salesforce.com/docs/platform/apex-ref/references/apex-ref/apex-connectapi-managedcontent-static-methods.html) · [CMS delivery reference](https://developer.salesforce.com/docs/platform/apex-ref/references/apex-ref/apex-connectapi-managedcontentdelivery-static-methods.html)

Commerce cart fixtures are available from API 50.0 through 68.0. A declared
scratch org shape must include `OrderManagement` to expose `ConnectApi.CommerceCart`.

| `ConnectApi.CommerceCart` method | Parameters | Result type in `ConnectApi` |
| --- | --- | --- |
| `createCart` | `(String, ConnectApi.CartInput)` | `CartSummary` |
| `getCartSummary` | `(String, String, String)` | `CartSummary` |
| `getCartItems` | Three `String` parameters, four `String` parameters, or four `String` parameters followed by `ConnectApi.CartItemSortOrder` | `CartItemCollection` |
| `addItemToCart` | `(String, String, String, ConnectApi.CartItemInput)` | `CartItem` |
| `updateCartItem` | `(String, String, String, String, ConnectApi.CartItemInput)` | `CartItem` |
| `deleteCart` | `(String, String, String)` | void |
| `deleteCartItem` | `(String, String, String, String)` | void |

Encode cart input DTOs as JSON objects containing their non-null fields. Use
Apex names for sort-order enum values, for example `"CreatedDateAsc"`. Configure
each cart response or service error with its own request arguments. Salesforce
handles live cart state and pricing. [Salesforce CommerceCart reference](https://developer.salesforce.com/docs/platform/apex-ref/references/apex-ref/apex-connectapi-commercecart-static-methods.html)

The product detail fixtures return `ConnectApi.ProductDetail`. Each
`ConnectApi.CommerceCatalog.getProduct` overload takes three `String` arguments
for the store, effective account, and product IDs, followed by the parameters
below. `ConnectApi.CommerceStorePricing.getProductPrice(String, String, String)`
accepts those same IDs at API 50.0–68.0 and returns a `ConnectApi.ProductPrice`.

| Controller source API | Additional `getProduct` parameters |
| --- | --- |
| 50.0–63.0 | `List<String>, Boolean, List<String>, Boolean, Boolean, Boolean` |
| 57.0–64.0 | Two `List<String>` arguments followed by seven `Boolean` arguments |
| 64.0–65.0 | Two `List<String>` arguments, seven `Boolean` arguments, and one `String` |
| 65.0–68.0 | Two `List<String>` arguments, eight `Boolean` arguments, and one `String` |

Use the field values, media entries, currency, and unit price that the local
controller needs. [Salesforce CommerceCatalog reference](https://developer.salesforce.com/docs/platform/apex-ref/references/apex-ref/apex-connectapi-commercecatalog-static-methods.html) · [Salesforce CommerceStorePricing reference](https://developer.salesforce.com/docs/platform/apex-ref/references/apex-ref/apex-connectapi-commercestorepricing-static-methods.html)

A matching success produces the declared Apex result type and its typed nested
DTOs. Use `"error": "Your controlled message"` in place of `result` to throw a
`ConnectApi.ConnectApiException`.

Configured previews raise a `ConnectApi.ConnectApiException` when a listed
overload has no matching fixture. Other overloads follow their existing local
dispatch. The error includes the signature and omits the
argument values. Responses include `X-Glade-ConnectApi-Fixture` with the ID of
each matched fixture. Each request reads a fixture snapshot for its own
project. Edits take effect on the next server-side invocation, including a new
preview request after browser refresh. Native Apex test-context rules still apply.
Live Einstein inference, CMS publication, and content permissions remain hosted.

## Known limitations

- Static graph references are conservative and may over-select.
- Dynamic Apex and metadata-driven dispatch reduce confidence.
- Global and public managed-package APIs are never safe-delete candidates.
- Browser fixture execution is limited to the listed ConnectApi methods.
- Compatibility and support-map generation remain plugin-owned.

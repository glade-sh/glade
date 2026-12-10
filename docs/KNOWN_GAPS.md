# Known gaps

Generated from the first-party compat plugin capability catalog.

These areas are unsupported or partly supported in the local runtime.
See the [known limitations](https://glade.sh/guide/known-limitations) for a guide to current limits.

## Automation

### `automation.assignment.scope`: Assignment rule scope

- Status: `unsupported`
- Gap: The local assignment rule implementation is bounded to the supported Lead and Case metadata and checked selection paths; it does not establish full hosted assignment behavior.

### `automation.duplicate.matching`: Duplicate matching scope

- Status: `unsupported`
- Gap: Glade evaluates activated standard Account, Contact and Lead rules, custom Exact and eight fuzzy field methods, the captured fuzzy OR groups and three-fuzzy-item rules. Four-fuzzy-item rules run through the generic evaluator and lack a native capture. Metaphone 3 uses the published encoder. Surname comparisons and Company Name Syllable Alignment still miss native matches or differ in confidence. Captured Person Account rules, standard Contact/Lead cross-object rules, one-field custom mappings and Allow+Report sets are supported. Multi-field custom mappings remain unenforced. Fuzzy custom and Person Account rules have no captured field-difference list. Some repeat-edit baselines, standard and flow update reports, and `runAsCurrentUser` remain gaps. See [fuzzy matching and capture probes](DUPLICATE_FUZZY_MATCHING.md) and [duplicate rule evaluation](DUPLICATE_RULE_EVALUATION.md).

### `automation.flow.hosted`: Hosted Flow and unsupported nodes

- Status: `unsupported`
- Gap: Screen and wait nodes, after-delete Flow and hosted scheduling are outside the local Flow contract.

## DML

### `dml.text-write-trim.scope`: Text write trimming set

- Status: `unsupported`
- Gap: Plain Text writes trim space and tab, and a value empty afterwards becomes null (captured on Account Name and Site and custom Name). Base already trims spaces on STRING fields. Other control characters (CR, LF, VT, FF, NUL) were not captured and keep base behavior. A blank Name was not captured; Glade keeps REQUIRED_FIELD_MISSING.

## Events

### `events.change.delivery`: Change-event hosted delivery

- Status: `unsupported`
- Gap: Local change-event journal and subscriber execution do not establish hosted event streaming or delivery timing.

## Limits

### `limits.exact-salesforce-accounting`: Exact hosted Salesforce governor accounting

- Status: `unsupported`
- Gap: Exact Salesforce runtime counter deltas require hosted execution accounting and remain outside deterministic local execution.

## Local API server

### `server.rest-breadth.hosted-auth-live-org-deploy`: Hosted auth, live-org Tooling, and deployment services

- Status: `unsupported`
- Gap: OAuth token issuance, live org-only Tooling objects, live metadata deploy/retrieve, and broader hosted REST namespaces require Salesforce services.

## Platform

### `platform.hosted-services`: Hosted DataWeave, Slack, and ConnectApi services

- Status: `unsupported`
- Gap: DataWeave scripts that use Salesforce-hosted resources or engine features beyond the local module and format subset require Salesforce. Slack workspace installation, account linking, and message delivery require a connected workspace. Live Chatter, Einstein, CMS, Commerce, and Data Cloud services require Salesforce. See [the release policy](RELEASE_POLICY.md) for local workflows.

## SOQL

### `soql.default-order.scope`: Default order without ORDER BY

- Status: `unsupported`
- Gap: A default index order for custom-object Id queries remains unresolved. The captured Account query with a lone Name prefix LIKE uses ascending Name for covered projections. The Account-to-Contacts subquery with a lone LastName prefix LIKE uses descending LastName. Compound filters and GROUP BY remain outside those rules.
- All custom-object Id reads and child subqueries in `custom_query_describe_order` followed the explicit Id control under each insert permutation. On local custom metadata, an unfiltered, unwindowed DeveloperName projection uses case-sensitive DeveloperName order.
- For local custom objects, the by-name record-type map lists sorted labels followed by Master. Child relationships visit child type, then field. The replay includes all 27 unnamed relationships from the Developer scratch orgs. Global describe visits the captured local custom object keys in deployment order before the custom metadata key. List custom setting `getAll()` visits keys in insertion order.

## Security

### `security.default-permissions.scope`: Default permission scope

- Status: `unsupported`
- Gap: Local default permission behavior covers the checked configurations and does not establish full hosted permission parity.

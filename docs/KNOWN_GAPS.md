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

### `platform.exclusions`: Excluded platforms

- Status: `unsupported`
- Gap: DataWeave and Slack are excluded and unsupported. ConnectApi types are passive
  shapes; its hosted services are not implemented (see release policy).

## SOQL

### `soql.default-order.scope`: Default order without ORDER BY

- Status: `unsupported`
- Gap: Only the captured shapes return index order: an Account query whose entire WHERE clause is a Name prefix LIKE (ascending Name), and an Account to Contacts child subquery whose entire WHERE clause is a LastName prefix LIKE (descending LastName). Compound filters, other child objects, Name on children, GROUP BY, custom objects and describe order keep Id order and are not fitted.

## Security

### `security.default-permissions.scope`: Default permission scope

- Status: `unsupported`
- Gap: Local default permission behavior covers the checked configurations and does not establish full hosted permission parity.

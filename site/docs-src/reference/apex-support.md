---
description: Which Apex language features, System methods and platform services run in Glade, and their limits.
pageType: reference
canonicalTask: /what-works
---

# Apex support

Which Apex features run in Glade, and where they stop. [What works](/what-works)
has the short answer and a search for single methods.

Glade supports Salesforce API 50.0–68.0 for Apex, LWC and Visualforce. Apex
below 50.0 runs as 50.0, with a notice. LWC bundles at 50.0–57.0 are compiled
with 58.0 rules. A supported version does not mean a full copy of Salesforce.
See the [version table](/guide/known-limitations#api-versions-are-separate-contracts).
The optional native DataWeave toolchain covers CSV to typed Apex records in local tests.
ConnectApi provides type shapes, selected Apex test behavior, and a local
plain-text Account record feed. The [local Slack preview](/guide/local-api-server#preview-an-apex-slack-app)
and Apex test harness share project Slack app and view definitions.

## Start here

Classes, triggers, SOQL, DML and SObjects are the main paths. Check the limits
below before you move a team workflow. Glade does not replace Salesforce for
live services, auth or exact production governor accounting.

## Support by area {#local-surface-matrix}

This table is included from the maintained repository compatibility source.
Its raw status labels describe that source's local scope. They are not a
platform-wide parity percentage or a verification claim for the current release.

<!--@include: ../../../docs/COMPATIBILITY.md#initial-matrix-->

## Limits by area {#limits-by-area}

### Runs locally with limits

These areas cover useful local test paths. They are not exact Salesforce
service behavior.

| Area | Current limit |
| --- | --- |
| Core standard library | Common `System`, `String`, date/time, math, assertions, labels, URLs, user info, and collection paths are covered. Method-level details live in the standard-library report. |
| Schema and describe APIs | Local describe supports checked object, field, record type, child relationship, data category metadata, and generated standard-object metadata. Hosted full-org metadata services remain outside the local model. |
| JSON, regex, encoding, and crypto | Serialization, parsing, regex, base64, hex, URL encoding, and digest rows are supported for the checked local contract. |
| HTTP, SOAP, and callout mocks | Request and response mock paths work for tests. Glade does not perform live outbound service calls. |
| Messaging | Local message and result objects, template rendering, attachment retrieval, send options, and invocation counts are covered. Glade does not deliver email, push, or other live messages. |
| Visualforce controller and page rendering | Preview feature. PageReference, messages, current page, controller helpers, local `/apex/<PageName>` routes, common standard components, page lifecycle paths, signed view state with CSRF checks, transient field omission, static resources, uploads, remoting envelopes, Lightning Out/LWC dependency diagnostics, AJAX refresh paths, and local PDF fallback output are modeled for local development. Salesforce chrome, every component edge, exact lifecycle timing, Apex `PageReference.getContent*` output, and byte-for-byte PDF output remain outside the local contract. |
| Local LWC workbench and routes | Preview feature. `/` and `/lwc` open the Workbench Console with Component Lab and Page Workbench, `/lwc/builder` opens the page composer, and preview routes cover components, record/app/home pages, tabs, actions, utility bars, Flow screens/actions, configured community pages, and direct community components. |
| Local LWC data and services | Preview feature with local-data limits. Apex wire, selected LDS/UI API shims, local record mutations, schema/label/resource/user/community modules, bounded managed-content reads, navigation, LMS, toast/resource loading, `lightning/refresh`, Flow events, console and utility local models, practical base-component shims, and packaged SLDS 2 and classic SLDS assets run through local models. Experience Builder mutations and learning-platform APIs reject explicitly and remain hosted-only. See [Local LWC shell](/guide/lwc-local-shell) and [`docs/LWC_SUPPORT.md`](https://github.com/glade-sh/glade/blob/main/docs/LWC_SUPPORT.md). |
| Visualforce Lightning Out for LWCs | Preview feature with limits. Visualforce-backed tab redirects and `/apex/<PageName>` Lightning Out hosts use the shared local LWC runtime. Hosted Lightning Out lifecycle timing and exact Salesforce chrome remain Salesforce checks. |
| Search and SOSL helpers | Local deterministic Search and SOSL rows are supported. Hosted ranking, analyzers, synonyms, and external indexes are not modeled. |
| Test helpers | Tracked `Test.*` local helper rows are supported. Hosted service accounting, packaged-resource expansion, and live External Service execution remain explicit gaps. |
| Local test harness and request context | Request/UIRequest context, install/uninstall hooks, sandbox post-copy helpers, scheduled Apex, QuickAction DTOs, BusinessHours calendars and holidays, seeded approval routing, and TrailblazerIdentity helper calls have deterministic local models. Live hosted engines are not contacted. |

### Requires Salesforce

Check this list before relying on Glade for a project.

| Area | Why it is outside the current local contract |
| --- | --- |
| Live Salesforce auth and sessions | The local server exposes local stubs. It does not implement real Salesforce OAuth, session validation, or org identity services. |
| Live service APIs | Answers zone search, password reset output, live identity/admin mutation, and hosted process/service engines require Salesforce-hosted data or execution. |
| Exact hosted Visualforce behavior | Glade serves local Visualforce pages for development. It does not promise Salesforce-hosted chrome, every component edge, exact lifecycle timing, Apex `PageReference.getContent*` output, every remoting/browser behavior, or byte-for-byte PDF output. |
| Exact hosted Lightning Experience behavior | The local LWC shell does not promise Salesforce-hosted app chrome, hosted permission assignment, full UI API and GraphQL semantics, every `lightning-*` base component edge, exact SLDS fidelity, Flow Builder behavior, live EMP streaming, hosted utility chrome, or every Lightning Out edge. Console workspace APIs and utility-bar APIs have local models for development; exact hosted console behavior remains a Salesforce check. The package-exposed base-component module surface resolves locally with practical shims, including common button/card/layout/formatted-number contracts, with a small source-backed allowlist for simple base components. |
| REST and Tooling APIs outside the local baseline | The local API server covers the checked local baseline, including Composite Batch, Tree, and Composite Graph local requests over supported subrequests, Bulk API v2 simple query jobs, layout/default-value metadata, metadata job status, and local Tooling responses. Bulk API locator paging, Streaming/PubSub, GraphQL, live metadata deploy/retrieve, live auth, and live org-only Tooling APIs remain outside the local contract. |
| Live outbound side effects | Real callouts, delivered email, push notifications, and external service mutations are not performed. Tests should use local mocks and result objects. |
| Exact Salesforce governor accounting | Glade tracks deterministic local limits. Salesforce's full production accounting and every platform-specific counter are not complete. |

Example diagnostic:

```text
UnsupportedFeature: unsupported call "Search.unavailable local search/SOSL surface"
```

## FormulaEval

`Formula.builder()` creates a local `FormulaEval.FormulaInstance` for a
supported formula and context type. An instance can evaluate a record and list
its referenced fields; template parsing and numeric-null handling are available
as builder options. Evaluation uses Glade's local formula model, so this does
not imply complete Salesforce formula parity. An expression outside the
modeled subset reports a local unsupported-feature error.

## Record identity and conversions

Custom metadata records preserve their owner namespace separately from the
namespace of the metadata type. `NamespacePrefix` and `QualifiedApiName` use
record ownership in the checked SOQL and identity paths. This does not imply
that every owner-qualified string is accepted by `getInstance`.

Record-list assignment and explicit casts can fail even when a list is empty;
the checked method-return conversions have different rules. See
[execution and conversion details](#execution-and-conversion-details).

## Local Flow execution {#local-flow-execution}

Local DML loads active record-triggered Flows from project metadata. The
`recordTriggerType` selects create, update, create-and-update, or delete;
local execution handles before-save and after-save Flows, plus explicit `Delete`
Flows in the before-delete phase. After-delete Flows are not executed locally.
The checked paths cover entry filters, decisions, assignments, supported record
lookup/create/update/delete, loops, subflows, and Apex actions. For supported
after-save entry criteria, `doesRequireRecordChangedToMeetCriteria` compares the
current record with its prior state. `$Record` and `$Record__Prior` support the
captured current/prior record behavior. `Invocable.Action` can call supported
local Flow actions and returns local result/error objects.

Screen and wait nodes remain unsupported. Hosted scheduling, interactive Flow
screens, and the full hosted Flow engine remain outside the local contract.
An unmodeled node is not proof that the whole Flow runs correctly.

`glade check` reports `GLADEAUTO001` workflow warnings, `GLADEAUTO002` Flow
warnings, and `GLADEAUTO003` for an automation file skipped because it could
not be read or parsed. Other files continue to load. `GLADEAUTO004` is an error
for invalid supported Flow definitions, such as a bad triggering-record field
reference. Inspect diagnostics before relying on an automation result.

## Language rules {#language}

Glade checks Apex source against a Salesforce-backed compiler contract before
local execution. The current catalog contains 400 checked language-rule rows:
121 reserved-identifier rows and 279 additional accept or reject controls. In
total, 51 rows are accept controls and 349 are rejection controls.

This is a checked compatibility set. It is not a claim that every Apex language
or hosted platform behavior runs locally.

### Scope and provenance

- **Applies to:** the Glade source this site was built from. For an installed
  binary, run `glade version`; a different release can differ.
- **Counts:** taken from `docs/APEX_LANGUAGE_COMPATIBILITY.md` in the
  repository.
- **Evidence:** each row names a Salesforce comparison and the Glade commit
  used. The catalog and the scratch-org comparator live in the first-party
  `glade-tools` repository, not in the product. This page does not list the rows.

### Reserved identifiers

Apex identifiers are case-insensitive. Glade rejects all 121 Salesforce
reserved words in non-method source declaration identifier contexts:

```text
abstract activate and any array as asc autonomous begin bigdecimal blob
boolean break bulk by byte case cast catch char class collect commit const
continue currency date datetime decimal default delete desc do double else
end enum exception exit export extends false final finally float for from
global goto group having hint if implements import in inner insert instanceof
int integer interface into join like limit list long loop map merge new not
null nulls number object of on or outer override package parallel pragma
private protected public retrieve return rollback select set short sobject
sort static string super switch synchronized system testmethod then this
throw time transaction trigger true try undelete update upsert using virtual
void webservice when where while
```

Both `currency` and `CuRrEnCy` are therefore invalid variable names. The check
also covers type, constructor, field, property, parameter, enhanced-for, catch,
trigger, and enum-constant declaration names.

Salesforce permits most reserved words as method names. Glade preserves those
method names, including `currency()` and `void()`. Grammar keywords that
Salesforce always reserves remain invalid as methods: `trigger`, `insert`,
`update`, `upsert`, `delete`, `undelete`, `merge`, `new`, `for`, and `select`.

Schema and API references such as `Invoice__c` and `Amount__c` use their own
naming contract.

### Identifier shape

Apex source identifiers must start with an ASCII letter, contain only ASCII
letters, digits, and underscores, contain no consecutive or trailing
underscores, and be no longer than 255 characters.

The declaration parser reports:

- `APEXPARSE002` for a reserved source identifier; and
- `APEXPARSE003` for an invalid identifier shape or length.

Those diagnostics preserve the original spelling and exact identifier range
through `glade parse`, project indexing, `glade check`, `glade test`, and editor
diagnostics. Tests with an invalid identifier are reported as compile errors
and are not executed.

Anonymous `glade exec` applies the same checks before execution but reports
`GLADESEMA_ANONYMOUS_PARSE`, with the spelling and byte position. Apex source
rename operations reject an invalid target before creating edits and return an
`Invalid identifier` error rather than an `APEXPARSE` code.

### Broader checked rules

The remaining catalog rows cover annotation placement and arguments,
declaration and generic type contracts, inheritance and visibility, variable
scope and statements, trigger and REST declarations, SOQL/SOSL clauses and bind
types, namespace precedence, and source API-version gates.

Every supported row identifies its Salesforce evidence, expected compiler
outcome, owning Glade subsystem, exact product regression test, and pinned Glade
commit. Maintainers can replay every row against a Salesforce scratch org and
the pinned Glade binary.

Salesforce remains the validation gate for behavior outside this checked set and
for hosted services, deployment, metadata, permissions, and exact production
runtime behavior.

### Execution and conversion details {#execution-and-conversion-details}

The checked runtime cases also cover these distinctions:

- A classic `for` initializer and an enhanced-for variable are scoped to the
  loop; sibling loops may reuse their names.
- User-defined `equals` and `hashCode` methods participate in the checked
  method-dispatch and collection contracts. A method named `equals` is not
  automatically a built-in collection operation.
- A typed null keeps its declared type for overload selection. An untyped
  `null` does not select an overload by an imagined runtime value.
- A final collection reference can still have mutable elements. Incrementing
  a supported numeric element does not reassign the final variable.
- Generic-interface and List-to-SObject casts preserve the captured runtime
  type checks. A cast does not turn every list into a compatible record list.
- Static SOQL binds cover checked parenthesized expressions, indexed values,
  and lexical bindings. Colons inside strings are not bind expressions.

For non-query lists, assigning or explicitly casting a `List<SObject>` view
of one concrete record list to an unrelated concrete record-list type raises
`TypeException`, including for an empty list. The checked method-return path
allows that conversion and preserves the original runtime list type. Query
results use their own conversion rules; do not generalize this return rule to
assignments, arguments, or every list cast.

#### Legacy queried-record reads

For source API 43.0 and earlier, assigning to a queried root record enables
captured legacy behavior where omitted scalar or parent fields can read as
null. Even a same-value assignment counts; DML alone does not. Trigger records,
parent/subquery projections, and child collections have separate rules.
API 44.0 and later retain missing-field errors for these reads.
This compatibility detail does not extend the release support window below
Apex 50.0.

## Related

- [What works](/what-works)
- [Repository Apex language compatibility reference](https://github.com/glade-sh/glade/blob/main/docs/APEX_LANGUAGE_COMPATIBILITY.md)
- [Run tests](/guide/workflows/apex-tests)
- [Project reports](/guide/rich-local-workflows)

---
pageType: compatibility
canonicalTask: /guide/support-map
---

# What Glade runs locally

<script setup>
import GladeSupportExplorer from '../../.vitepress/theme/GladeSupportExplorer.vue'
import releaseManifest from '../../release-manifest.json'

const stable = releaseManifest.version
const verifiedVersion = 'v0.3.16'
const authorityUrl = `https://github.com/glade-sh/glade/releases/download/${stable}/salesforce-release-authority.json`
const releaseUrl = `https://github.com/glade-sh/glade/releases/tag/${stable}`
</script>

<div class="docs-intro">
  <p class="docs-intro-eyebrow">Capabilities</p>
  <p>Use this page to see what Glade runs locally, what runs with named limits, and what still requires Salesforce or a plugin.</p>
  <p>Deciding on a pilot? Jump to <a href="#project-fit">Does Glade fit this project?</a> or the <a href="#release-evidence-and-scope">current release evidence</a>.</p>
</div>

<GladeSupportExplorer />

## Does Glade fit this project? {#project-fit}

Pick the row that matches the path you want to run. Each row names the next step.

| Fit | What it covers | Next step |
| --- | --- | --- |
| Good first pilot | A bounded test that uses locally modeled behavior: Apex parse, check, and test, SOQL, DML, triggers, and SObjects, with callouts and live side effects mocked. | Run one named test in the [Quickstart](/guide/quickstart). Keep your Salesforce validation gate. |
| Needs a compatibility check | Paths that involve permissions and sharing, automation (Flow, assignment rules, duplicate rules), managed packages, or modeled services such as messaging, HTTP and SOAP mocks, and search. These run locally with named limits. | Look the area up in the [capability lookup](#support-explorer-heading) and read [known limitations](/guide/known-limitations). Confirm the exact behavior in Salesforce. |
| Requires Salesforce | Hosted services and final validation: live OAuth and sessions, deployment and retrieval, hosted Tooling objects, approval routing, Experience Cloud configuration, and email, notification, and event delivery. DataWeave and Slack are unsupported. | Test those paths in an org. See [Requires Salesforce](#requires-salesforce) below and [known limitations](/guide/known-limitations). |

## Release evidence and scope

Each release's evidence applies to the checks listed in its report. Keep a
Salesforce validation gate for your project.

### Current stable release

| Release | Checks passed against Salesforce | Published evidence |
| --- | --- | --- |
| {{ stable }} | 477 of 477 required checks, including 412 compiler, 53 runtime, and 12 lifecycle checks (totals verified for v0.3.16) | <a :href="authorityUrl">Release authority</a>, [Salesforce Correctness run](https://github.com/glade-sh/glade-tools/actions/runs/45769809160/attempts/1) for v0.3.16, and <a :href="releaseUrl">release notes</a> |

<p v-if="stable !== verifiedVersion"><strong>Totals are for {{ verifiedVersion }}.</strong> The current stable release is {{ stable }}. Read its <a :href="releaseUrl">release notes</a> and authority file for its own check totals.</p>

The full CodeQL scan for v0.3.16 did not finish, so its results were not
uploaded. Required CI, the Security workflow, and the Salesforce Correctness
check passed on the release commit. See [Security & trust](/guide/security-trust)
for the scan limits.

The release authority file identifies the check and links it to the tagged
commit. The linked run's `salesforce-correctness-evidence` artifact contains
the check totals. Earlier releases are listed under
[Earlier releases](#earlier-releases).

**Stable download: Glade {{ releaseManifest.version }}.** The search results at
the top of the page describe selected local behavior. The generated capability catalog is
incomplete: its Flow limits and Platform Cache entries summarize selected behavior, and an absent
entry is not a support claim. Check the [Apex support reference](/reference/apex-support)
and [automation guide](/guide/automation) as well. Checked Apex and runtime
reports carry the method-level detail; the [local LWC shell guide](/guide/lwc-local-shell)
has route and module detail. The [release evidence](#release-evidence-and-scope)
above lists the checks that ran for a specific release.

## Before you adopt Glade

- Your local loop uses supported Apex parse, check, test, SOQL, DML, trigger, and SObject paths.
- Your test suite can mock callouts and live side effects.
- Your project can tolerate explicit unsupported diagnostics for Salesforce-hosted services.
- You will keep a Salesforce validation gate for features Glade does not model.
- You will use first-party plugins for capability reports and advisory scans instead of expecting those scanners in base `glade --help`.

The supported window is **Apex 62.0-68.0, LWC and Visualforce 59.0-67.0**.
Apex source API below 62.0 is unsupported, even when the loader preserves the
version. Execute Anonymous admits Tooling GET at API 38.0–68.0, Tooling POST at 65.0–68.0, and native Apex SOAP at 38.0–68.0. Legacy SOAP has its own routing rules.
Explicit LWC bundle versions must be whole versions from 59.0 through 68.0;
unversioned bundles use compiler default 68.0. The supported LWC window still
ends at 67.0. Local HTTP endpoints
separately support 60.0, 65.0, 66.0, 67.0, and 68.0 (default 65.0).

Glade supports local [DataWeave script execution in Apex tests](/reference/cli#glade-toolchain),
[plain-text Account feeds through ConnectApi](/guide/workflows/lwc-preview#try-a-local-account-feed),
and [project Apex Slack apps](/guide/local-api-server#preview-an-apex-slack-app).
Hosted ConnectApi services require Salesforce. Do not change project metadata
merely to avoid a version error. See the
[quickstart version box](/guide/quickstart#api-versions-are-separate-contracts)
and [known limitations](/guide/known-limitations).

## Status key

<div class="docs-support-legend" aria-label="Capability status legend">
  <div class="docs-support-legend-card docs-support-legend-card-supported" aria-label="Runs locally">
    <span class="docs-status-chip docs-status-supported">Runs locally</span>
  </div>
  <div class="docs-support-legend-card docs-support-legend-card-partial" aria-label="Runs locally with limits">
    <span class="docs-status-chip docs-status-partial">Runs locally with limits</span>
  </div>
  <div class="docs-support-legend-card docs-support-legend-card-unsupported" aria-label="Requires Salesforce">
    <span class="docs-status-chip docs-status-unsupported">Requires Salesforce</span>
  </div>
  <div class="docs-support-legend-card docs-support-legend-card-unknown" aria-label="Not measured">
    <span class="docs-status-chip docs-status-unknown">Not measured</span>
  </div>
</div>

Execution, modeled behavior, and evidence answer different questions. A
`supported` row can execute a deterministic local model without reproducing a
hosted service. `partial` and `stub` remain separate raw statuses in the lookup;
`unknown` means not measured.

For example, `Answers.findSimilar` returns a deterministic empty list locally.
That is local execution, not hosted similarity search. Read the behavior note
and source evidence before using a status in an adoption decision.

`GLADERUNTIME001` marks a body that the Apex parser accepts but the local VM
cannot lower. That body is compile-ready for `glade check`, but it receives no
runtime-support credit and local test execution reports `UnsupportedFeature`.


## Runs locally

These areas are the main local development contract.

| Area | What to expect |
| --- | --- |
| Apex parsing and project indexing | Large Salesforce DX projects, nested types, namespace tokens, stable parse diagnostics, and case-insensitive rejection of all 121 Salesforce reserved words in non-method source identifier contexts. See [Apex language compatibility](/reference/apex-language-compatibility). |
| Project configuration and package contracts | `glade.yml` and Salesforce DX discovery cover package dirs, default namespace, namespace remaps, source-backed managed package dependencies, captured package artifacts, package shims, org features, storage, and local limits. |
| Semantic checks | Checked annotation, declaration, type, inheritance, trigger, statement, SOQL/SOSL, API-version, local, assignment, overload, and return-path rules, with token ranges for the supported VM subset. |
| Local Apex tests | `@isTest`, `@TestSetup`, isolated org state, static reset, governor windows, async drain, stack frames, JSON, and JUnit output. |
| SOQL, DML, triggers, and SObjects | Static and dynamic SOQL, DML statements, `Database.*` result objects, trigger context, schema-backed SObjects, and local SQLite-backed storage. |
| Local API server | Salesforce-style REST discovery, SObject CRUD, query/queryAll, limits and record counts, userinfo stubs, Tooling `executeAnonymous`, local Tooling source/schema metadata queries, Composite sObject insert, Composite Batch, Tree, and Graph local requests, Bulk API v2 simple query jobs, layout/default-value metadata, metadata job status, reset endpoints, and optional SQLite persistence. |
| Editor and debug tools | LSP diagnostics, symbols, hover, completion, rename, semantic tokens, DAP stepping, watch mode, and trace/profile reports. |

## Runs locally with limits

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

## Requires Salesforce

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

## Area details

| Area | Status | Notes |
| --- | --- | --- |
| Apex front end | <span class="docs-status-chip docs-status-supported">Runs locally</span> | Parser, project loader, symbols, semantic checks, LSP, and diagnostics form the starting point. The checked compiler contract contains 400 language-rule rows. |
| Runtime and tests | <span class="docs-status-chip docs-status-supported">Runs locally</span> | VM execution, local tests, SObjects, SOQL, DML, triggers, async drain, and local storage are the core contract. |
| Local Salesforce API | <span class="docs-status-chip docs-status-supported">Runs locally</span> | Useful for local REST, SObject CRUD/query, record count, Tooling `executeAnonymous`, and local source/schema metadata flows. It is not a hosted-org replacement. |
| Standard library | <span class="docs-status-chip docs-status-limited">Runs locally with limits</span> | Core Apex types, collections and selected platform APIs have local implementations. Read the behavior notes for modeled behavior and hosted-service limits. |
| Platform service APIs | <span class="docs-status-chip docs-status-supported">Runs locally</span> | Deterministic DTO and harness rows are modeled when the capability report says supported. Hosted service execution stays explicitly unsupported. |

## Standard library families

These summaries highlight local implementations and named boundaries. Open the
source report for detailed behavior notes and regression-test links.

| Family | Status | Note |
| --- | --- | --- |
| `Database` | Runs locally | |
| Date, Datetime, Time, TimeZone | Runs locally | |
| String, Decimal, Boolean, Math | Runs locally with limits | Decimal division gap. |
| System, Assert, Limits | Runs locally with limits | Hosted gaps. |
| Schema and SObject | Runs locally with limits | Hosted gaps. |
| Test helpers | Runs locally with limits | Hosted gaps. |
| JSON, Pattern, EncodingUtil, Crypto | Runs locally | |
| ApexPages and PageReference | Runs locally with limits | Controller rows run; hosted rendering gaps. |
| HTTP and WebServiceCallout | Runs locally with limits | Mock rows run; live transport gaps. |
| Messaging | Runs locally with limits | Hosted delivery gaps. |
| Search and SOSL helpers | Runs locally with limits | Hosted ranking gap. |
| UserInfo, URL, Label, and TrailblazerIdentity | Runs locally | Broad local capability. |
| Type, FeatureManagement, and Exception | Runs locally with limits | Hosted package gap. |
| Local test harness and request context | Runs locally with limits | Hosted and malformed-input gaps. |
| Hosted-service and platform boundary rows | Requires Salesforce | Stable diagnostics. |

The local test harness and request-context group includes Approval list
processing, BusinessHours, QuickAction, Request, UIRequest, Sandbox,
Schedulable, and AccessLevel rows. The hosted-service boundary group includes
the deterministic local Answers stub, the ResetPasswordResult row, and the
stable UnsupportedFeature diagnostic row.

## Capability claims

Use the listed behavior and limits to decide whether a local workflow fits
your project. The notes highlight selected implementations and known
boundaries; an unlisted API can still run locally. Follow the source reports
below for implementation and regression-test evidence, then run your project's
tests in Glade and retain a Salesforce validation gate for platform behavior.

## Drill down

Use this page first, then open the method-level report when you need the checked row.

- Method-level standard-library rows: [`docs/STDLIB_COVERAGE.md`](https://github.com/glade-sh/glade/blob/main/docs/STDLIB_COVERAGE.md)
- Compatibility dashboard: [`docs/COMPATIBILITY_DASHBOARD.md`](https://github.com/glade-sh/glade/blob/main/docs/COMPATIBILITY_DASHBOARD.md)
- [Known limitations](/guide/known-limitations)
- Standard-object coverage: [`docs/STANDARD_OBJECT_COVERAGE.md`](https://github.com/glade-sh/glade/blob/main/docs/STANDARD_OBJECT_COVERAGE.md)
- Standard-object schema: [`docs/STANDARD_OBJECT_SCHEMA.md`](https://github.com/glade-sh/glade/blob/main/docs/STANDARD_OBJECT_SCHEMA.md)
- Local LWC shell guide: [Local LWC shell](/guide/lwc-local-shell)
- Release and plugin boundaries: [Security & trust](/guide/security-trust)

## Earlier releases

Historical evidence. Each row applies only to the release named in it.

| Release | What was checked | Published evidence |
| --- | --- | --- |
| v0.3.15 | 477 of 477 required checks, including 412 compiler, 53 runtime, and 12 lifecycle checks | [Release authority](https://github.com/glade-sh/glade/releases/download/v0.3.15/salesforce-release-authority.json) and [Salesforce Correctness run](https://github.com/glade-sh/glade-tools/actions/runs/45454112936/attempts/1) |
| v0.2.15 | 475 of 475 required Salesforce checks (410 compiler, 53 runtime, 12 lifecycle). The release also published checksums, SBOMs, and attestations. | [Salesforce authority](https://downloads.glade.sh/v0.2.15/salesforce-release-authority.json) and [release assets](https://github.com/glade-sh/glade/releases/tag/v0.2.15) |
| v0.2.14 | Release checks for the tagged Glade and Glade Tools commits. | [Release assets](https://github.com/glade-sh/glade/releases/tag/v0.2.14) |
| v0.2.13 | Checksums and attestations for the published archives. | [Release assets](https://github.com/glade-sh/glade/releases/tag/v0.2.13) |
| v0.2.12 | 475 of 475 Salesforce checks passed for the tag. | [Tagged validation](https://github.com/glade-sh/glade/blob/v0.2.12/docs/PRIVATE_CORPUS_ASSURANCE.md#tagged-v0212-product-validation) |
| v0.2.11 | Published support snapshot for 184 required surfaces. | [Historical report](https://github.com/glade-sh/glade/blob/v0.2.11/docs/PRIVATE_CORPUS_ASSURANCE.md) |

---
description: Preview record pages, app pages, Flow screens and actions, with saved contexts, data and service shims.
pageType: reference
canonicalTask: /guide/lwc-local-shell
---

# LWC preview options

For pages, contexts, routes and services. To open a component, [Preview LWC](/guide/workflows/lwc-preview) is enough. The shell renders supported local models from your project: bundle metadata, FlexiPages, custom apps and tabs, quick actions, community contexts, Apex, labels, resources and fixtures. It does not contact Salesforce or replace hosted Lightning Experience.

## Start options {#setup}

```bash
glade dev lwc --open
glade dev lwc --context accountRecord --open
glade dev lwc --target record-page --object Account --record 001000000000001 --page Account_Record_Page --open
glade dev lwc --context-file config/lwc-contexts.json --context accountRecord --open
glade dev lwc --db .glade/local.sqlite --open
glade dev lwc --port 8080
glade dev lwc --addr 127.0.0.1:0 --ready-file /tmp/glade-lwc-ready.json
```

The names are yours: use contexts, objects, records and pages that exist in your project. The printed base URL opens the Workbench Console at `/`; `/lwc` is the stable home link. **Component Lab** filters exposed components, reads target metadata and `@api` properties, edits preview properties and page context, and switches desktop, tablet and phone sizes. **Page Workbench** groups discovered routes. `/lwc/builder` composes a page: drag components into regions, switch layouts and search local records. The debug dock shows Console, Apex, LDS Cache, Network, Events and Issues, including recent saves and rebuilds. The server watches LWC, Apex and static resource files.

The ready file has `url`, `selectedUrl`, `selectedContext` and every route. Startup prints at most eight. The VS Code extension does not manage this server yet.

A release includes the LWC toolchain (`glade toolchain status`). In a Glade source checkout, install it with `glade toolchain install --from <checkout>`; never point `--from` at a Salesforce project. Bundle `apiVersion` rules are in [LWC support](/reference/lwc-support#api-versions).

## Context presets

Put reusable contexts in `glade.lwc.json` at the project root. Record pages read the database you pass with `--db` (see [Work with local data](/guide/workflows/local-data)):

```json
{
  "defaultContext": "accountRecord",
  "contexts": {
    "accountRecord": {
      "target": "recordPage",
      "objectApiName": "Account",
      "recordId": "001000000000001",
      "page": "Account_Record_Page",
      "app": "Sales",
      "tab": "Accounts",
      "formFactor": "Large",
      "state": {
        "c__mode": "demo"
      }
    },
    "salesDashboard": {
      "target": "appPage",
      "page": "Sales_Dashboard",
      "app": "Sales",
      "formFactor": "Large"
    },
    "ldsRecord": {
      "target": "component",
      "component": "c:recordProbe",
      "objectApiName": "Account",
      "recordId": "001000000000001",
      "app": "Sales",
      "formFactor": "Large"
    },
    "recordAction": {
      "target": "recordAction",
      "objectApiName": "Account",
      "recordId": "001000000000001",
      "action": "Update_Status",
      "app": "Sales",
      "formFactor": "Large"
    },
    "utilityBar": {
      "target": "utilityBar",
      "page": "Support_Utility",
      "app": "Support",
      "formFactor": "Large"
    },
    "membershipFlow": {
      "target": "flowScreen",
      "component": "c:communityFlow2",
      "app": "Support",
      "formFactor": "Large",
      "flow": {
        "apiName": "Membership_Flow",
        "inputVariables": {
          "recordId": "001000000000001"
        }
      }
    },
    "baseComponents": {
      "target": "component",
      "component": "c:baseComponentHost",
      "app": "Sales",
      "formFactor": "Large"
    },
    "communityAccount": {
      "target": "communityPage",
      "component": "c:communityProbe",
      "page": "Account",
      "formFactor": "Large",
      "community": {
        "site": "Partner_Portal",
        "basePath": "/partners",
        "siteId": "0DM000000000001",
        "networkId": "0DB000000000001",
        "guest": true,
        "language": "en-US"
      },
      "pageReference": {
        "type": "comm__namedPage",
        "attributes": {
          "name": "Account"
        },
        "state": {
          "c__view": "summary"
        }
      }
    }
  }
}
```

Supported targets are `component`, `urlAddressable`, `recordPage`, `appPage`,
`homePage`, `tab`, `recordAction`, `globalAction`, `utilityBar`, `flowScreen`,
`flowAction`, and `communityPage`. Community routes are preset-backed; use
`--context` or `--context-file` to select them. Community presets carry site,
base path, site ID, network ID, guest mode, language, and optional `comm__*`
PageReference data. Flow presets carry `flow.apiName` and optional
`flow.inputVariables`. Direct flags include `--component`, `--object`,
`--record`, `--page`, `--tab`, `--action`, `--app`, `--flow`,
`--flow-input key=value`, `--form-factor`, and repeated `--state key=value` for
non-community routes. Use `--context-file` when the presets live somewhere
other than the project-root `glade.lwc.json`:

```bash
glade dev lwc --project . --context-file config/lwc-contexts.json --context accountRecord --open
```

Direct flags override preset fields.

## Routes

The printed base URL opens the Workbench Console at `/`. `/lwc` opens the same
console for stable links. Component Lab handles one exposed component and Page
Workbench groups discovered routes. The startup banner shows at most eight
routes; the list below documents the stable route shapes for scripts and
bookmarks:

```text
/
/lwc
/lwc/preview/component/<namespace>/<component>
/lwc/preview/cmp/<namespace>/<component>?c__name=value
/lwc/preview/record/<Object>/<recordId>?page=<FlexiPage>
/lwc/preview/app/<Page>
/lwc/preview/home/<Page>
/lwc/preview/tab/<Tab>
/lwc/preview/utility/<UtilityBar>
/lwc/preview/flow/<FlowApiName>
/lwc/preview/action/<Object>/<recordId>/<ActionName>
/lwc/preview/action/global/<ActionName>
/lwc/preview/community/<site>/<page>
/lwc/preview/community/<site>/cmp/<namespace>/<component>
```

The shell uses `*.js-meta.xml` exposure and targets, FlexiPage regions and
properties, custom application navigation, and custom tab metadata.
Visualforce-backed custom tabs redirect to `/apex/<Page>` when the project
defines one.
URL-addressable routes pass `c__*` state through the local PageReference.
Quick action routes mount LWC-backed action metadata and pass action context
attributes. Unsupported action metadata returns `GLADELWC070`; unsupported
action types return `GLADELWC015`.
Utility-bar routes resolve `UtilityBar` FlexiPages, mount utility items, and
pass local workspace utility context.
Flow-screen routes resolve `flowScreen` presets, mount `lightning__FlowScreen`
components, and pass Flow input variables and local navigation events.
Flow-action routes use the quick-action route shape and require
`lightning__FlowAction` metadata.
Community routes resolve `communityPage` presets, mount
`lightningCommunity__Page` components, mount `lightningCommunity__Default`
direct components, expose community base path, site ID, network ID, guest mode,
language, and use a local `lightningCommunity__Theme_Layout` wrapper boundary
when one is present.
The generated route list includes direct components, app pages, record pages
with a sample record ID, home pages, tabs, URL-addressable components,
utility bars, Flow screens, LWC-backed actions, and configured community pages.

## Local context JSON

Tools can read the current local shell state:

```text
/lightning/local/context.json
/lightning/local/objects.json?q=acc
/lightning/local/records.json?object=Account&q=local
```

The JSON includes active route, PageReference, route context, mounted
components, discovered apps, route list, named context presets, default and
selected context names, diagnostics when present, and service support for Apex,
LDS, UI API shims, navigation, labels, resources, LMS, quick actions, base
components, Experience Cloud context, Visualforce host support, and toast. The
object and record endpoints expose the active local org data used by the
builder's record-page pickers.

## Data and services

The LWC shell supports:

- Apex wire and imperative imports through `@salesforce/apex/CLASS_NAME.methodName`
  in the LWC shell and Visualforce Lightning Out.
- Local Apex controller execution through the Glade VM, with request user
  context, deterministic cache keys for cacheable Apex wires, and
  `refreshApex` forced refreshes. Overloaded `@AuraEnabled` controller methods
  return `GLADELWC013` instead of picking an arbitrary overload.
- Raw imperative Apex calls can also post params to
  `/lightning/apex/<Class>/<method>`.
- `lightning/uiRecordApi` `getRecord`, `getRecords`, `getRecordCreateDefaults`,
  create, update, delete, field helper functions, and record-input helper
  functions against local records. `getRecord` plus create, update, and delete
  are browser-checked in the LWC shell and Visualforce Lightning Out.
  `optionalFields` are accepted; unknown required fields return a wire error and
  unknown optional fields are skipped. Soft-deleted records read as not found.
  Create defaults include object info, record defaults, and a create-mode
  layout from project field sections when `.layout-meta.xml` is available, with
  a generated full layout from createable fields as the local fallback.
- `lightning/uiObjectInfoApi` `getObjectInfo`, `getObjectInfos`,
  `getPicklistValues`, and `getPicklistValuesByRecordType` against local schema
  metadata. `getObjectInfo` is browser-checked in the LWC shell and Visualforce
  Lightning Out. Compatibility exports remain available from
  `lightning/uiRecordApi`.
- `lightning/uiLayoutApi` `getLayout` returns the same local Record Layout
  shape. `formFactor` is accepted, but distinct mobile/tablet layout variants
  remain a Salesforce check.
- `lightning/uiRelatedListApi` `getRelatedListRecords` for deterministic local
  child-relationship data. Compatibility export remains available from
  `lightning/uiRecordApi`; related-list metadata adapters remain a Salesforce
  check.
- `lightning/uiAppsApi` for local app, tab, and route metadata.
- `lightning/uiListsApi` for deterministic local list info, list rows, and list
  preferences. Local list metadata writes return a named unsupported error.
- `lightning/graphql` and `lightning/uiGraphQLApi` for the local UI API GraphQL
  response envelope. Deep GraphQL query semantics remain a Salesforce check.
- `notifyRecordUpdateAvailable`, `getRecordNotifyChange`, and `refreshApex`
  refresh matching local record wires through the browser LDS cache.
- Deprecated `lightning/uiListApi` `getListUi` reports `GLADELWC050`; use
  `getRelatedListRecords` or local Apex.
- `@salesforce/schema` object and field tokens.
- `@salesforce/label`, `@salesforce/resourceUrl`, and
  `@salesforce/contentAssetUrl`.
- Static resource subpaths for local scripts, styles, and images.
- `@salesforce/client/formFactor`, `@salesforce/customPermission/*`, and
  `@salesforce/userPermission/*` shims for package components that branch on
  form factor or permissions.
- `@salesforce/user`, checked `@salesforce/i18n` values, and
  `lightning/navigation` basics. `@salesforce/user/isGuest` reads active
  community guest context and remains false on non-community routes.
- `@salesforce/community/basePath`, `@salesforce/community/Id`,
  `@salesforce/site/Id`, and `@salesforce/site/activeLanguages` for active
  community routes. Missing IDs export empty strings and report `GLADELWC102`.
- `experience/cmsDeliveryApi` for deterministic managed-content reads from the
  active local community context. Hosted delivery, personalization, and cache
  behavior remain Salesforce checks.
- `experience/cmsEditorApi` and `experience/blockBuilderApi` for local context
  and selection reads. Mutations reject with `GLADELWC094` and `GLADELWC093`.
- `lightning/uiLearningPlatformApi` is hosted-only; learning item and program
  calls reject with `GLADELWC095`.
- `@salesforce/apexContinuation` as a simulated local continuation helper for
  Promise-shaped controller flows. Hosted servlet continuation scheduling stays
  Salesforce-only.
- `comm__namedPage`, `comm__loginPage`, `comm__managedContentPage`,
  `comm__recordPage`, and `comm__recordRelationshipPage` local URL generation.
- `lightning/messageService`, `lightning/platformResourceLoader`,
  `lightning/platformShowToastEvent`, `lightning/showToastEvent`, and
  `lightning/toast` shims in the shell and Visualforce Lightning Out where the
  support table names that host.
- `lightning/platformWorkspaceApi` console approximation for local tab info,
  open/close/focus, refresh, highlight, label/icon helpers, and console wire
  values.
- `lightning/platformUtilityBarApi` utility item discovery and local
  open/close/minimize/focus, label, icon, highlighted-state, and callback
  helpers for utility-bar route tests.
- `lightning/alert`, `lightning/confirm`, `lightning/prompt`,
  `lightning/configProvider`, and `lightning/pageReferenceUtils` shims for
  overlay flows, icon token lookup, localization helpers, and default field
  value encode/decode helpers.
- `lightning/actions`, `lightning/flowSupport`, `lightning/refresh`, and
  `lightning/empApi` practical local shims for quick-action events, flow-screen
  events, in-page refresh handlers, and deterministic in-page EMP pub/sub.
- `lightning/flow` and `lightning/flowSupport` for local Flow screen hosts and
  navigation events. This is not Flow Builder.
- Datatable, record forms, input fields, output fields, and local LDS/UI API
  form messages.
- Practical local implementations for every public `lightning/*` name exposed
  by `lightning-base-components@1.28.19-alpha`: 118 module names checked from
  the npm package. Renderable components get local renderers; service and
  helper modules get local shims.
- Source-backed local implementations for an allowlist of base components:
  `lightning-badge`, `lightning-breadcrumb`, `lightning-breadcrumbs`,
  `lightning-button-group`, `lightning-datatable`, `lightning-input-field`,
  `lightning-messages`, `lightning-output-field`,
  `lightning-record-edit-form`, `lightning-record-form`,
  `lightning-record-picker`, `lightning-record-view-form`,
  `lightning-menu-subheader`, and `lightning-vertical-navigation-item`.
- Expanded checked `lightning-*` modules. The set includes modal body/header/footer, alert/prompt/toast
  surfaces, display and formatted value helpers, name/location/address inputs,
  picklist and grouped combobox, barcode scanner, progress, tree and tree
  grid, map, carousel, vertical navigation variants, stacked tabs, and local
  overlay/popover containers.
- Deeper practical base-component contracts for common local development:
  button and icon-button variants, `lightning-card` title/actions/footer slots,
  `lightning-layout` alignment and sizing classes, and
  `lightning-formatted-number` decimal, currency, percent, and percent-fixed
  output.
- Packaged local SLDS 2 styling for shell and base-component previews, with
  classic SLDS assets available from the same runtime asset tree.

`CurrentPageReference` reports the local route context. `NavigationMixin`
supports local URL generation and navigation for supported page targets.

The [LWC support matrix](/reference/lwc-support) lists what the shell supports. To maintain the shell or its fixtures, see
[glade-tools](/maintainer/glade-tools).
Community routes have local Go and Playwright runtime coverage.

## Fixtures

At startup, Glade infers local org state from the project schema and loads Glade
storage fixtures from `data/*.json`. Use those fixtures for records that
record-page LWCs and LDS wires should read.

```text
apex-project/
  glade.lwc.json
  data/file-rows.json
  force-app/main/default/lwc/
  force-app/main/default/flexipages/
  force-app/main/default/tabs/
  sfdx-project.json
```

To keep records across restarts, seed a database with `glade db seed` and pass it with `--db`.

## Example: an Account feed {#account-feed}

From a Glade source checkout:

```bash
glade dev lwc --project testdata/local-tests/chatter-record-feed --context chatterRecord --port 8080 --open
```

Open `/lwc/preview/record/Account/001000000000001AAA?page=Account_Chatter`, type a plain-text message and choose **Post**. Refresh to see the saved item; Apex `ConnectApi.ChatterFeeds` handles both calls. To keep it across restarts:

```bash
glade db seed --project testdata/local-tests/chatter-record-feed --db .glade/chatter-demo.sqlite testdata/local-tests/chatter-record-feed/data/accounts.json
glade dev lwc --project testdata/local-tests/chatter-record-feed --db .glade/chatter-demo.sqlite --context chatterRecord --port 8080 --open
```

## Diagnostics

Unsupported metadata, invalid context presets, unsupported navigation targets,
unsupported base components, unsupported local base-component attributes,
missing SLDS assets, and unsupported Salesforce services return named
`GLADELWC` diagnostics instead of calling Salesforce. Visibility rules use
`GLADELWC034`, overloaded `@AuraEnabled` controller methods use
`GLADELWC013`, unsupported local base-component attributes use `GLADELWC061`,
community context and navigation issues use `GLADELWC100` through
`GLADELWC103`, and Lightning Out host issues use `GLADELWC080` through
`GLADELWC082`.
The Workbench Console debug dock records Console, Apex, LDS Cache, Network,
Events, and Issues. It includes recent save and rebuild runs, text and problem
filters, clearing, collapse, and resize controls. The context panel, browser
console, and `/lightning/local/context.json` expose the same local state.

## Current limits

Glade serves a local Lightning shell. It does not replace hosted Lightning
Experience, live auth, permissions, full UI API, broad LDS cross-adapter
coalescing, every `lightning-*` base component edge, exact SLDS fidelity, full
Experience Cloud menus, hosted managed-content delivery and mutations, hosted
validation behavior, or
every Lightning Out edge. The workspace API models console state for
development; exact hosted console behavior remains a Salesforce check. The
Flow shell is not Flow Builder, and local EMP API is deterministic in-page event
simulation, not live streaming. Record forms use local `getRecord` and
`updateRecord` support, not full hosted edit-flow behavior. Apex params must be
object-shaped; `undefined` wire params suppress invocation and `null` is passed
as an explicit value.

Visualforce appears in this workflow only when a Visualforce-backed tab
redirects to `/apex/<Page>` or when a page shares the Lightning Out runtime.
Keep a Salesforce gate for hosted behavior and final deployment checks.

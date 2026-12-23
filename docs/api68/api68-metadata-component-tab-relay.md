# Component tab grants in describeTabs (API 50 to 68)

Capture paths are relative to `internal/apextest/testdata/conformance/`.

## Rule

`Schema.describeTabs()` omits a deployed Aura or LWC component tab (a
`CustomTab` with `auraComponent` or `lwcComponent`) unless the running user
holds both the app grant and a visible tab setting for that tab. An app with
only the app grant or only the tab grants shows none of its component tabs.
An app with the app grant and one of two tab grants shows that one tab.

The filter applies when all of these are true:

1. The org is a plain Developer org with no namespace.
2. The code runs in a saved test run, or in synchronous anonymous Apex.
3. Every Apex frame on the stack is saved at the same API, from 50.0 to 68.0.
4. The running user's locale and language are en_US.

Inside a test run, the caller shape and origin do not matter. The rows cover:

- direct calls and helpers, including public, virtual, abstract, global and
  inner classes, instance methods, property getters, two-deep calls, and
  helpers in the same or in another `@IsTest` class;
- helpers and test classes declared `with sharing`, `without sharing` or
  `inherited sharing`;
- `System.runAs` of the same user and of a new Standard User (that user holds
  no grant, so every component tab is hidden);
- `@TestSetup`, `SeeAllData=true`, and `Test.startTest`/`stopTest`;
- trigger, Flow invocable action, Queueable, future, batch, Schedulable and
  platform-event trigger origins.

A platform-event trigger runs as the Automated Process user, which holds no
grant, so it sees no component tab.

Native rows:

- NATIVE component-tab-relay-default component_tab_relay_visibility/org.tsv:2-39 istest 50.0-68.0
- NATIVE component-tab-caller-shapes component_tab_grant_contexts/org.tsv:2-61 istest 50.0 58.0 62.0 66.0 68.0
- NATIVE component-tab-sharing-runas-depth-instance-queueable-trigger component_tab_grant_contexts/org.tsv:62-96 istest 50.0 58.0 62.0 66.0 68.0
- NATIVE component-tab-anonymous component_tab_grant_contexts/org.tsv:97-101 anonymous 50.0 58.0 62.0 66.0 68.0
- NATIVE component-tab-sharing-inner-same-other-test component_tab_grant_shapes/org.tsv:2-31 istest 50.0 58.0 62.0 66.0 68.0
- NATIVE component-tab-runas-standard-user component_tab_grant_shapes/org.tsv:32-36 istest 50.0 58.0 62.0 66.0 68.0
- NATIVE component-tab-future-batch component_tab_grant_shapes/org.tsv:37-46 istest 50.0 58.0 62.0 66.0 68.0
- NATIVE component-tab-partial-grants component_tab_grant_shapes/org.tsv:47-56 istest 50.0 58.0 62.0 66.0 68.0
- NATIVE component-tab-anonymous-grants component_tab_grant_shapes/org.tsv:57-71 anonymous 50.0 58.0 62.0 66.0 68.0
- NATIVE component-tab-schedulable component_tab_grant_origins/org.tsv:2-6 istest 50.0 58.0 62.0 66.0 68.0
- NATIVE component-tab-platform-event-user component_tab_grant_origins/org.tsv:7-11 istest 50.0 58.0 62.0 66.0 68.0
- NATIVE component-tab-anonymous-shapes-trigger component_tab_grant_origins/org.tsv:12-21 anonymous 50.0 58.0 62.0 66.0 68.0
- NATIVE component-tab-granted case159_component_tab_identity/org.tsv:2-4 istest 62.0 67.0 68.0

`TestComponentTabRelayDefaultVisibilityNative` and
`TestComponentTabGrantContextsNative` replay these rows. The grant fixtures
were deployed with the highest phase API as the project's
`sourceApiVersion`; each class and trigger carried the phase API. The replay
does the same.

## Model

`internal/vm/describe_tabs_runtime.go`: `schemaDescribeTabs` applies the grant
filter (`componentTabGrants`) when `componentTabGrantView` holds. That
function checks the four conditions above. It replaces the earlier rule,
which held only for a direct call in an `@IsTest` method run by a System
Administrator.

## Kept at merge-base behavior

No native row covers these cases, so all deployed component tabs stay
visible. `TestComponentTabGrantViewBoundaries` pins each one:

- a test class and its helper saved at different APIs (68.0/60.0,
  60.0/68.0, 50.0/60.0), and anonymous Apex calling a helper at another API;
- every class at API 49.0;
- a `System.runAs` user whose locale and language are de_DE;
- a namespaced org;
- a Queueable enqueued by anonymous Apex.

Visualforce and Lightning requests keep the unfiltered view;
`TestComponentTabIdentityApexHostRoutes` in `internal/server` pins them.

## Known gap

A capture run that failed to deploy (and so is not evidence) suggested that a
`PermissionSetAssignment` inserted in the same transaction does not change
the native describeTabs result. Glade reads assignments live, so it would
show tabs the new assignment grants. This needs its own capture and is not
modeled here.

# Visualforce API floor evidence and remaining probes

Scratch orgs were created and deleted on 2026-11-24. Native observations and
source are in `internal/visualforce/testdata/api_floor_native.json`; the matching
data-driven tests are in `internal/visualforce/api_floor_native_conformance_test.go`.
Metadata was deployed separately for the class, component and page. Each
`PageReference.getContent()` call in an Apex test failed with Salesforce's
"Methods defined as TestMethod do not support getContent call" restriction;
supplemental anonymous Apex `getContent()` observations use explicit boolean
markers and do not retain org-specific HTML.

## Inventory

| Rule | Claimed boundary | Native rows | Status |
| --- | --- | --- | --- |
| Page/component metadata version | Glade parity floor 50 | 49–68 | All three resources deployed at every version; Tooling API confirmed the 49 page, component and controller were stored at 49. The assumption that Salesforce rejects 49 is contradicted. Glade Tooling reports 49.0 for the captured page and component sidecars. Glade retains its runtime floor at 50.0. |
| `apex:inputField ignoreEditPermissionForRendering` | Catalog 49 | 48/49/50, true/false/omitted | Native rejects the attribute at 48 and accepts it at 49/50; omitted controls deploy; Glade matches these acceptance, diagnostic and text-input render markers. User-permission effects remain a neighbor probe. |
| Page `cspHeader` | Catalog 55 | 54/55, true/false/omitted. V14 also has reduced header observations at 59/67. | All boundary cases deployed and matched the basic render markers. Full header values at 54/55 remain a neighbor probe. |
| Page/component `shouldAlwaysEscapeExpressionLanguage` | Catalog 57 | 56/57, true/false/omitted | All deployed. For the captured expression, both page and component literal output escaped in each row. More expression contexts remain neighbor probes. |
| Page expression in HTML attribute and script string | No observed 56/57 difference | 56/57, true/false/omitted | Page attribute was escaped and script string raw in all six captures. Component attribute and script contexts remain neighbor probes. |
| `apex:slds lightningStyleMode` | Catalog 65 | 64/65, `SLDS1`, `scoped`; 65 `Auto`, `auto`, `slds1`, empty, expression | At 64 the attribute is rejected. At 65 `Auto` and `SLDS1` are accepted case-insensitively; the other captured values are rejected. Glade validates these observed cases. |
| Expression language, standard components, controller and extension binding, escaping, rendering | No additional direct VF version gates found | Base page rendered at 49–68. Extension rendered at 49, 50, 54, 55, 56, 57, 64, 65, 68. V01–V15 include 59/67 and V01 also includes 68. | Captured markers match. |
| Form action and remoting invocation | No direct VF version gates found | V09/V10 form actions and V13 remoting at 59/67 | The floor fixture has deploy and render markers. Browser interactions for that fixture remain pending. |

The sidecar is read by `resource.EffectiveVisualforceAPIVersionForProject`; the
project version is the fallback. `PreserveSource` currently clamps positive
whole source versions below 50 to 50 and rejects versions above 68. The
component catalog records the attribute versions. Glade enforces the SLDS and
inputField boundaries from native rows. The base capture covers the fixture at
every version from 49 through 68.

## Local validation

- `TestPresentationValidationOutcomeIdentity/malformed_utf8` matched the
  golden output on the base `ffede6081b` and on the Visualforce code at
  `dc3cc50a97`.
- With the current test and native rows overlaid onto the base in a temporary
  worktree, the 64.0 SLDS1 and 48.0 inputField rejection tests failed as
  expected. Base Glade accepted both. Both cases passed on the Visualforce
  branch with the version gates.
- The Visualforce `NativeConformance` tests, V15 browser conformance with
  system Chromium, resource and API-version checks, and Visualforce vet passed.
  Changed Go files were already formatted.
- All 430 top-level tests listed by Go for `./internal/visualforce` passed
  with system Chromium. The executor reset after 416 passes. A second run
  passed the 14 remaining tests, and the combined logs cover the full set.

## Processing instructions

On 2026-11-26, a Developer scratch org was used to deploy independent page
fixtures at 50.0, 59.0, 62.0, and 67.0. Anonymous Apex at the corresponding API
called URL-based PageReference.getContent() for each fixture. The rows in
org.tsv record deployment diagnostics or the exact fixture fragments in the
response. The scratch org was deleted after capture.

## NEIGHBOR PROBES

These observations are not claimed by the fixture. Use the owned sources in
`api_floor_native.json`, create a scratch org, deploy the page, component and
classes with the listed sidecar versions, then delete the org. Redirect all
Salesforce output to private files and retain only credential-free observations.
When `getContent` in an Apex test fails, record the exact error and use the
existing authenticated Visualforce browser capture for interaction and headers.
The 2026-11-24 browser attempts ended in the org shell before reaching the
Visualforce page. For a new run, use `sf org open --target-org <scratch-alias>
--path /apex/<probe-page> --url-only --json` with stdout and stderr redirected
to private files. Read the frontdoor URL from the JSON directly into the
browser and verify the fixture marker on the Visualforce route before capturing
an interaction.

**HUB LIMIT (2026-11-25).** Scratch creation returned `LIMIT_EXCEEDED` on
all three configured Dev Hubs. One reached its active scratch-org limit and
two reached their daily scratch-org limits. A retry on the active-limit hub
also returned `LIMIT_EXCEEDED`. A later limits query confirmed all three
were still at quota. The CLI listed zero scratch orgs before and after the
creation attempts. The six probe families below still need native browser
captures.

| Route and versions | Exact source or variation | Expected observation to record |
| --- | --- | --- |
| Browser form and restricted-user permissions: 49, 50 | Standard Account controller page with `<apex:inputField value="{!Account.Name}" ignoreEditPermissionForRendering="true"/>`; compare `false` and omitted under a user without Account edit permission. | Deployment acceptance, rendered control and actual editability or exact authorization/render error. The captured admin marker does not establish permission behavior. |
| Browser GET and response headers: 54, 55 | Fixture page with `cspHeader="true"`, `false`, and omitted, one deployment per variant. | Deployment acceptance, HTTP status, complete CSP header value after normalizing only org-specific hosts, and any error. V14 has reduced header observations at 59/67. The 54/55 markers cover page content. |
| Browser form action: 49, 50, 54, 55, 56, 57, 64, 65, 68 | Change `VfFloorController` to add `public Boolean acted {get;set;}` and change `act()` to `{ acted=true; return null; }`; add `<apex:outputText id="acted" value="{!acted}"/>` inside the form and click the existing `Act` command button. | Deployment acceptance, initial and post-click output, action error or navigation, and request/response stage. |
| Browser remoting invocation: 49, 50, 54, 55, 56, 57, 64, 65, 68 | Use the fixture controller's `@RemoteAction remoteEcho`; add a script calling `Visualforce.remoting.Manager.invokeAction('{!$RemoteAction.VfFloorController.remoteEcho}', 'hello', callback, {escape:false})`, with the callback displaying result and event status. | Deployment acceptance, callback result/status or exact error, and observable escaping. Do not retain session tokens or URLs. |
| More expression-escape contexts: 56, 57 | Fixture component with `shouldAlwaysEscapeExpressionLanguage` true/false/omitted; add expressions in an HTML attribute and script string, plus `<apex:outputText escape="false">` for comparison. The corresponding page contexts have been captured. | Deployment acceptance and each independently identified output fragment or exact error. Existing component markers cover the fixture's text-node and outputText cases. |
| SLDS mode rendering: 64, 65 | Fixture page plus `<apex:slds lightningStyleMode="SLDS1"/>`; separately test `Auto` and omitted. | Acceptance or exact diagnostic, emitted stylesheet markup and response error. The captured test establishes acceptance and invalid-value diagnostics, not stylesheet parity. |

Run follow-up boundary neighbors if any outcome differs. Preserve behavior for
uncaptured cases; no new rule should be inferred solely from a catalog version.

The catalog also contains historical attribute labels at 10–18, 20–35, 37,
39, 41 and 43; these are catalog data, not version gates in Glade. Their
individual entries are in `component_catalog.go`; no boundary-pair parity is
claimed for those labels.

# API-version conformance gaps

Candidate `761a77253f5ec15e63ba0d44626e6fd08b963228` was the comparison base. Each row is a whole API
version. The HTTP columns use the request version. The source column uses the
version of the Apex being compiled or executed, including a saved class or
trigger sidecar where applicable. A checked row covers the recorded request,
source and observation. Salesforce lists every version below in the native
`/services/data/` discovery response.

## Route matrix

- **REST** uses the advertised endpoint window plus admitted record, composite,
  and capture-specific routes. **R** marks native discovery/resource rows in
  [rest_api_version_routes.json][rest] replayed by
  `TestRESTAPIVersionRouteConformance`. At 59 and 64 the shared discovery routes
  have a recorded local window exclusion. **K** marks the native Knowledge
  describe matrix replayed by `TestRESTAPIWindowNativeConformance`.
- **Tooling** separates ordinary query/describe from three narrower HTTP
  captures. **T** marks native rows at every API in
  [tooling-tests][tooling-tests], [builtin symbols][symbols] and
  [compile results][compile-results], replayed by the corresponding
  `TestTooling*NativeConformance` tests. **R** refers to the Tooling query and
  discovery rows in the REST fixture. **S** means the ordinary Tooling
  `/sobjects` admission has a local smoke assertion in `TestToolingAPIVersionAvailability`.
- **Anonymous Apex** describes HTTP transport. Tooling GET finalizer replays
  cover 50–68. **E** marks the empty GET and failure checks in
  `TestNeighborToolingExecuteAnonymousNativeRouting`. **P** marks the version
  forwarding checks for Tooling POST or SOAP. Those checks assert local
  transport behavior. The native POST 405 for the child-alias body is checked
  separately at 67 and 68 by the same neighbor test.
- **Metadata deploy** describes the local REST `/metadata/deployRequest` job.
  **L** marks its lifecycle test at the default version. The job uses loaded
  project metadata and has no independent request-version gate after REST
  admission. Saved-source deployments and Apex `Metadata.Operations` are
  covered separately below.
- **SOQL** describes HTTP `/query` and `/queryAll`. **D** marks the four-deep
  REST query rows in [rest-api-window/org.tsv][window], replayed by
  `TestRESTAPIWindowNativeConformance`. **H** marks the historical query and
  locator capture at 62–64 in
  [rest_api_version_routes/org.tsv][historical], replayed by
  `TestRESTHistoricalQueryAndRecordNativeConformance`,
  `TestRESTHistoricalQueryContinuationNativeConformance`, and
  `TestRESTQueryOptionsNativeConformance`.

| API | REST | Tooling | Anonymous Apex | Metadata deploy | SOQL |
| --- | --- | --- | --- | --- | --- |
| 50 | K | T | GET | Outside window | D |
| 51 | K | T | GET | Outside window | D |
| 52 | K | T | GET | Outside window | D |
| 53 | K | T | GET | Outside window | D |
| 54 | K | T | GET | Outside window | D |
| 55 | K | T | GET | Outside window | D |
| 56 | K | T | GET | Outside window | D |
| 57 | K | T | GET | Outside window | D, four-deep rejects |
| 58 | K | T | GET | Outside window | D, four-deep accepts |
| 59 | K, R | T, R | GET | Outside window | D, R |
| 60 | Window, K, R | Ordinary, T, R | GET E, POST/SOAP source rejection P | Job admitted | Ordinary query, D, R |
| 61 | K | T | GET E | Outside window | D |
| 62 | Record/composite exceptions, K, MessagingSession | T | GET E | Outside window | Historical query, D, H |
| 63 | Selected record/composite exceptions, K | T | GET | Outside window | Historical query, D, H |
| 64 | Selected record/composite exceptions, K, R | T, R | GET | Outside window | Historical query, D, H, R |
| 65 | Window, K, R | Ordinary, T, R | GET, POST/SOAP source window | Job admitted, L | Ordinary query and queryAll GET continuation, D, R |
| 66 | Window, K, MessagingSession | Ordinary, T, S, four objects enter discovery | GET, POST forwarding P | Job admitted | Ordinary query, D |
| 67 | Window, K, R | Ordinary, T, R | GET, POST/SOAP forwarding P | Job admitted | Ordinary query, D, R |
| 68 | Window, K, R | Ordinary, T, R | GET, child-alias GET and POST checks | Job admitted | Ordinary query, D, R |

The 62 MessagingSession cell now replays the existing
[`rest-describe` row][messaging] through the public router. The 65/66 field
presence boundary was already checked. The 65/66 Tooling object boundary is
checked by `TestToolingAPIVersionAvailability`. The built-in symbol request switches from native 404 to 200 at 67.
The 67/68 Tooling compile results boundary has native status and body on both sides. Tooling source
`ApiVersion` serialization has its own [fixture][tooling-source] at the
68 endpoint and is checked by `TestToolingSourceAPIVersionNativeConformance`.

**Tooling GET `executeAnonymous` finalizers (APIs 50–68).** The Tooling GET
and `glade exec` replays check both captured Future submissions through job
and Account readback. Both Futures complete. When the finalizer throws, the
body Account survives and the Queueable completes. When the finalizer holds
the body's savepoint, the body rolls back and the Queueable fails with zero
errors and `Not Serializable: System.Savepoint`.
[Throw](../../internal/gladecli/testdata/deferred_finalizer_failure/org.tsv) ·
[Savepoint](../../internal/gladecli/testdata/deferred_finalizer_savepoint/org.tsv)

**Anonymous after-commit subscriber isolation (open, APIs 62.0 and 67.0).** The C4 replay retains one pre-NPE write with user type `AutomatedProcess` in Salesforce. Glade retains this write on Tooling GET. CLI, SOAP and Tooling POST still need parity on their admitted versions. A failing publication must leave healthy Apex and Flow writes from a separate publication intact. [C4 replay](../../internal/apextest/testdata/conformance/event_trigger_exceptions_c4/anonymous.tsv)

**Anonymous debugger after-commit delivery (open, API 62.0).** PE08B rolls back the publication on both debugger routes. For the committed publication in PE08D, Salesforce records one Flow entry and the debugger records zero. Delivery must isolate rejected live launches and preserve independent SQLite commits. [Native rows](../../internal/apextest/testdata/conformance/platform_event_flow_elements/extended/native/api62/org.tsv) · [Debugger replay](../../internal/gladecli/testdata/conformance/dap_after_commit/dap_after_commit_native_test.go)

**Persisted Playground finalizer transactions (open, APIs 62.0 and 67.0).** A finalizer exception can prevent saving a successful Queueable body. The native savepoint replay rolls back the body and records a failed Queueable with `Not Serializable: System.Savepoint`. Playground reports an invalid savepoint and persists no body Account or job record. [Savepoint replay](../../internal/gladecli/testdata/deferred_finalizer_savepoint/org.tsv)

**Visualforce remoting SQLite persistence.** The six captured Queueable submissions at APIs 50.0, 62.0 and 68.0 preserve their Account and job rows on reopen. [Queueable observations](../../internal/server/testdata/visualforce_remoting_async_drain/org.tsv)
With a configured store, buffered remoting, Remote Objects writes, and page postbacks save before acknowledging the mutation. Writes that Glade keeps live after a remoting or postback exception, and postback writes with queued jobs, are saved too. Salesforce rolls back a failed action's writes; Glade keeps them. Jobs queued by a page postback stay Queued; the postback does not run them.

**Visualforce remoting futures (open, APIs 59.0 and 67.0).** Salesforce returns an Account count of `0` from the action and creates the Account in the future. Glade returns `1` and writes it inline. Callback delivery must preserve the next action’s committed Account when the submitting action throws. [Capture and replay](../native-captures/visualforce_remoting_future/native-run.md)

## Apex source and saved deployment boundaries

**On-demand orchestration interviews (open, APIs 54.0–68.0).** Salesforce logs `STARTED` after two starts. At APIs 62.0 and 67.0 it commits two distinct background step IDs used by the work-item controls. Glade raises `System.TypeException` at `createInterview` and commits no steps. [Interview capture](../native-evidence/fixture-companion-deployment/native-run.md#orchestration-acceptance-controls) · [Committed steps](../native-evidence/nulls_order_orchestration_workitem_related/native-run.md)

Historical source loading preserves 50–68. The checked source window in
`internal/apexversion/support_generated.go` starts at 62. A saved deployment
capture shows acceptance or a compiler diagnostic for the class or trigger at
its recorded API. Its source version does not establish the version of the
Metadata API request that saved it.

| Source APIs | Native row and product coverage |
| --- | --- |
| 50 / 51 | [api50_51_gates][50] and `api50_51_refto`. Saved FIELDS compilation and runtime, Id hashing, formatting and reference targets have focused tests including `TestSOQLFieldsVersionNativeConformance` and `TestAPI5051ReftoNativeConformance`. |
| 51 / 52 | [api51_52_gates][51]. Finalizer and FlexQueue saved rows replay in `TestAPI5152GatesNativeConformance`. |
| 52 / 53 | [api52_53_gates][52]. DateTime formatting and Id diagnostics replay in `TestAPI5253GatesNativeConformance`. |
| 53 / 54 | [api53_54_changes][53]. Date, Id, describe and email rows replay in `TestAPI5354ChangesNativeConformance` and `TestDescribeAccessAPI5354NativeConformance`. |
| 54 / 55 | [api54_55_gates][54]. Aura annotations and saved user-mode rows replay in `TestAPI5455GatesNativeConformance`. |
| 55 / 56 | [api55_56_gates][55]. Saved Assert surface replay in `TestAPI5556GatesNativeConformance`. |
| 56 / 57 | [api56_57_gates][56]. Query-with-binds, access mode and string behavior replay in `TestAPI5657GatesNativeConformance`. |
| 57 / 58 | [api57_58_depth][57]. Saved Apex depth rows replay in `TestAPI5758DepthNativeConformance`. The REST depth and Knowledge field transitions have independent captures. |
| 58 / 59 | [apex_version_boundary_capture][saved] and `apex_url_version`. Comparator and base URL have saved rows. `TestBaseURLRemovalDiagnosticNativeConformance` checks the URL boundary. Headerless Knowledge describe has a separate HTTP boundary in `TestRESTAPIWindowHeaderlessNativeConformance`. |
| 59 / 60 | [api59_60_gates][59] and [saved-class rows][saved]. Callout rollback, savepoint release, and list iteration replay in `TestAPI5960GatesNativeConformance`. |
| 60 / 61 | [api60_61_private][60] covers saved override behavior. [soql_child_depth_levels][depth] covers the anonymous query-depth transition and the 62 control. Replayed by `TestAPI6061PrivateNativeConformance` and `TestSoqlChildDepthLevelsNativeConformance`. |
| 61 / 62 | [Pagination cursor rows][pagination] cover saved deploy and execution across 61–67. `TestPaginationCursorVersionsNativeConformance` replays them. |
| 62 / 63 | [Release gate rows][release] cover JSON exception serialization and reparenting. The saved test route was already checked. `TestExceptionJSONSerializationAnonymousNativeConformance` now replays JX12–JX18 on the anonymous call into the saved classes. |
| 63 / 64 | [Saved-class rows][saved] include the FormulaEval execution bracket. [Release gate deploy rows][deploy] record both email-header compiler rejections. |
| 64 / 65 | [Release gate deploy rows][deploy] cover saved compiler outcomes. `TestAbstractMethodRequiresExplicitAccessAtAPIVersion65` checks the abstract method access switch. |
| 65 / 66 | [Release gate deploy rows][deploy] bracket `@IsTest(critical=…)` and `testFor`. `TestAPEXReleaseGatesCompileConformance` now checks the exact 65 diagnostic for both captured boolean values. [Automated Process][automated] and [MessagingSession][messaging] have separate SOQL boundaries with `TestWithUserModeAutomatedProcessFollowsAPIVersion` and `TestMessagingCampaignNativeQueryVersionRoutes`. |
| 66 / 67 | `TestToolingExecuteAnonymousPreservesRequestVersion` and `TestSecurityEnforcedQueryIsRejectedAtAPIVersion67AndLater` check the `WITH SECURITY_ENFORCED` compiler transition. [security_access.json][security] replays native direct and dynamic SOQL at 62, 67 and 68. Default access and sharing have local policy tests. API 66 [Apex deployment guard][metadata-guard] and API 67 [Apex deployment DTO][metadata-dto] tests cover different operations. |
| 67 / 68 | [Release gate rows][release] include both saved versions for email headers. [security_access.json][security] includes 68 direct anonymous observations and identifies the individually captured named rows. The Tooling HTTP compile-results transition is independently covered. |

**Payment context in saved tests (APIs 51–68).** A `PaymentGatewayContext` initialized with a `SaleRequest` and `RequestType.AuthorizationReversal` returns the original request from `getPaymentRequest()` and the supplied enum from `getPaymentRequestType()`. All 18 saved-test observations are replayed. The API 50 fixture reports that the separate `AuthorizationReversalRequest` constructor requires API 51. [Native payment observations](../../internal/apextest/testdata/conformance/g2p_payment_adapter_neighbors/org.tsv#L21-L39)

**API 19 class retirement.** The local Metadata deploy job reports class retirement warnings on a successful deployment and reports component errors when a mixed deployment fails. Project analysis retains its warnings in both cases. [Native deployment observations](../../internal/apextest/testdata/conformance/api68_native/versioning/retirement/org.tsv)

## NEIGHBOR PROBES

| Route | Adjacent APIs | Capture needed |
| --- | --- | --- |
| REST discovery | 60 / 61, 61 / 62 | Repeat root, limits, sobjects, Account resource and composite resource GETs on the same org at 61. Add root and limits at 62. The REST fixture covers 60, and the separate 62 discovery capture covers sobjects, Account and composite. |
| REST describe | 61 / 62, 62 / 63 | Repeat MessagingSession describe with the same feature and profile. The 62 native absence is now replayed. The record route takes a wider gate at 62 and generic describe loses it at 63. |
| REST describe and deep SOQL | 56 / 57, 58 / 59, 63 / 64, 64 / 65, 67 / 68 | Hold the request headers and seed fixed. Probe the adjacent headerless Knowledge and deep-query shapes where the 57/58 special admission ends. For the `gate-rest-root-id` and `gate-rest-extra-from` 64 capture, repeat at 63 and 65. Repeat the 68-only variants at 67. The ordinary four-deep query already has observations at every API. |
| Tooling | 60 / 61, 65 / 66 | Capture ordinary `/tooling/sobjects` and ApexClass query at 61 and 66. The native 64/65 envelope is covered, while 66 currently has the generic admission smoke and the four-object presence checks. The `/tooling/tests`, builtin-symbol and compile-result captures are separate requests. |
| Tooling | 67 / 68 | Vary a single parameter or the body on `apexCompileResults` at both versions. The observed boundary applies to the captured empty JSON request. Repeat any hosted-only PlatformEventMigration operation before making a local assertion beyond the existing unsupported response. |
| Anonymous Apex | 59 / 60, 62 / 63, 64 / 65 | Send empty and valid GETs through the same endpoint. Record HTTP status, complete compiler payload, line and column. The 60–62 GET tests assert the empty-source diagnostic and successful dispatch to Apex. The 59, 63 and 64 adjacent HTTP answers are missing for those requests. |
| Anonymous Apex | 60 / 61, 64 / 65, 66 / 67 | Capture SOAP and Tooling POST independently with the same trivial source, then repeat the version-sensitive source on both sides of 66/67. Existing POST/SOAP forwarding tests are local contracts. The child-alias POST rejection belongs to the 67/68 request captured for that body. |
| Metadata deploy | 59 / 60, 60 / 61, 64 / 65 | Capture REST create, poll and details for the same check-only package as the common endpoint gate opens or closes. The default local lifecycle test has no matching native HTTP version series. |
| Metadata deploy | 64 / 65, 65 / 66, 66 / 67 | Preserve member API while varying deploy request API, then hold request API fixed and vary member API. Add a 64 class-level `critical` row with both captured Boolean inputs. For Apex `Metadata.Operations`, repeat the exact API 66 test guard at 65 and 67 before treating the DTO observations as evidence for that guard. |
| SOQL | 61 / 62, 64 / 65 | Run the same simple, grouped and TYPEOF `query`/`queryAll` at 61 and across 64/65 with one fixture. For paging, follow both the issued `/query/` URL and the corresponding `/queryAll/` URL using GET at 64 and 65. Existing older captures test the issued URL and other methods on `/queryAll/`. |
| Private Case criteria sharing | 50–68 | Captured. The API 50 retry with verified Private sharing matched all 18 neighboring named test rows. Neither the matching nor the nonmatching Case was visible to the reader, and the insert trigger observed zero rule shares. The [verified rows][case-phase] and [earlier API 50 result][case-phase-earlier] are preserved. |
| SOQL | 60 / 61, 65 / 66, 66 / 67 | Compare saved static SOQL against dynamic SOQL for the anonymous depth rows, and capture adjacent source APIs for security rows lacking a direct native bracket. Keep Automated Process, normal user, class sharing, trigger mode and explicit query modes fixed within each pair. Recheck the anonymous query-row counters in `NsProbe` at 66 before assigning the observed 67 change to a source boundary. |
| Profile field queries | 55–68 | **NEEDS-CAPTURE.** The 151 native GETs from a Developer scratch org without Knowledge cover all nine cases on REST `query`, REST `queryAll`, and Tooling `query` at APIs 50–54, plus all nine `query` and seven `queryAll` cases at API 55. The 362 pending GETs are the `missing` and `visible` `queryAll` cases and all nine Tooling cases at 55, plus all 27 cases per API at 56–68. Capture the native HTTP status and response for each pending request under the same org conditions. The recorded results establish parity only for the captured requests. [Capture facts](../../internal/apextest/testdata/conformance/g2p_profile_query/RUN-FACTS.txt) · [Native rows](../../internal/apextest/testdata/conformance/g2p_profile_query/org.tsv) · [Pending cases](../../internal/apextest/testdata/conformance/g2p_ledger/g2p-113-profile.tsv) |
| B5/B9 feature-object routes | 50 / 62 | NEEDS-CAPTURE. The six-profile retry captured API 50 object visibility, the Public Sector field inventory, and three anonymous and saved compiler diagnostics. The API 62 enabled DocGen and Fundraising shape assertions fail at API 50 because their objects are absent. The remaining controls require API 50 outcomes for the existing named static and dynamic queries, field and token access, reference facets, and write operations under the same profiles. Capture the exact rejection or result for each operation. The first API that exposes each object or `RegulatoryCode.ExternalUrl` remains unmeasured between 50 and 62. [B5/B9 capture facts](../../internal/apextest/testdata/conformance/standard_describe_profiles/b5b9_feature_objects/RUN-FACTS.txt) |
| Carried Profile and Email Services isolation | 50 / 51 | [Native rows][carried-isolation] cover 28 route groups per API in one plain Developer scratch org, with three repetitions per group. At 50, the anonymous baseline Profile LIMIT 1 returned Analytics Cloud Integration User in the first repetition and System Administrator in the next two, in both sharing modes. **NEEDS-CAPTURE** for cross-org comparisons at 50 and 51. Repeat baseline, redeploy and the two window controls in a second plain org and a Communities-provisioned org, and extra metadata in the Communities-provisioned org. Those comparisons have native rows at 62 and 67. |
| Scratch-country defaults | 50.0 | **NEEDS-CAPTURE.** Replay the GB and DE scratch definitions with the existing `CountryLocaleProbe` fixture through anonymous Apex and the saved `CountryLocaleProbeTest.observe` method. Record the organization and user locale defaults and the probe output for each route. Both campaign Dev Hub attempts returned `LIMIT_EXCEEDED` for daily scratch-org signups before either org was created. The fixture records both routes at 62.0 and 67.0. |
| Saved Apex deployment diagnostic | 50.0 | **NEEDS-CAPTURE.** Deploy the `DiagnosticProbe1` invalid String-to-Integer assignment with both the source and deployment request set to 50.0. Record the native message, line, and column. The same scratch signup limit prevented the deployment. The existing 62.0 and 67.0 deployment fixtures record line 3, column 10. |

[case-phase]: ../../internal/apextest/testdata/conformance/case_phase/named_source_versions/org.tsv
[case-phase-earlier]: ../../internal/apextest/testdata/conformance/case_phase/case-approval-test-phase/org.tsv
[rest]: ../../internal/server/testdata/rest_api_version_routes.json
[tooling-tests]: ../../internal/server/testdata/conformance/tooling-tests/org.tsv
[symbols]: ../../internal/server/testdata/conformance/tooling-symbols/org.tsv
[compile-results]: ../../internal/server/testdata/conformance/tooling-compile-results/org.tsv
[tooling-source]: ../../internal/server/testdata/conformance/tooling-source-api-version/org.tsv
[window]: ../../internal/server/testdata/conformance/rest-api-window/org.tsv
[historical]: ../../internal/server/testdata/conformance/rest_api_version_routes/org.tsv
[messaging]: ../../internal/apextest/testdata/conformance/messaging_campaign_presence/routes.tsv
[carried-isolation]: ../../internal/apextest/testdata/conformance/carried_conflict_isolation/org.tsv
[50]: ../native-evidence/api50_51_gates/native-run.md
[51]: ../native-evidence/api51_52_gates/native-run.md
[52]: ../native-evidence/api52_53_gates/native-run.md
[53]: ../native-evidence/api53_54_changes/native-run.md
[54]: ../native-evidence/api54_55_gates/native-run.md
[55]: ../native-evidence/api55_56_gates/native-run.md
[56]: ../native-evidence/api56_57_gates/native-run.md
[57]: ../native-evidence/api57_58_depth/native-run.md
[59]: ../native-evidence/api59_60_gates/native-run.md
[60]: ../native-evidence/api60_61_private/native-run.md
[saved]: ../../internal/apextest/testdata/conformance/apex_version_boundary_capture/org.tsv
[depth]: ../../internal/apextest/testdata/conformance/soql_child_depth_levels/org.tsv
[pagination]: ../../internal/apextest/testdata/conformance/pagination_cursor_versions/org.tsv
[release]: ../../internal/apextest/testdata/conformance/apex_release_gates/org.tsv
[deploy]: ../../internal/apextest/testdata/conformance/apex_release_gates/compile.tsv
[automated]: ../native-evidence/automated_process_user_mode/native-run.md
[security]: ../../internal/apextest/testdata/conformance/security_access.json
[metadata-guard]: ../../internal/apextest/metadata_deployment_guard_proof_test.go
[metadata-dto]: ../../internal/vm/platform_test.go

### Server quality review P1 findings

| Finding | Result | Regression test or outstanding evidence |
|---|---|---|
| 1. Bulk upsert empty cells and explicit nulls | FIXED | `TestBulkIngestUpsertEmptyAndExplicitNull` |
| 2. UI API decimal precision | FIXED | `TestUIAPIRecordCreatePreservesDecimalDigits`, `TestUIAPIRecordCreateRejectsOverflow` |
| 3. Tooling anonymous Apex method routing | NEEDS-CAPTURE | The existing v67/v68 host tests require POST success. The native 405 capture covers the child-alias body. See the ordinary POST probe below. |
| 4. Composite child content type | FIXED | `TestCompositeJSONContentTypeDoesNotDuplicateChildContentType` |
| 5. Deep SOQL alternate projections | NEEDS-CAPTURE | `TestRESTAPIWindowUncapturedQueryShapes` requires 404 for both projections at v64. See the v57, v58 and v64 REST probe below. |
| 6. Visualforce opaque markup | FIXED | `TestPageSourcePrevalidationKeepsOpaqueMarkup` |
| 7. Visualforce rejected sibling validation | FIXED | `TestRenderPageExcludesAPIRejectedSiblingFromFlowValidation`, `TestRenderPageExcludesAPIRejectedSiblingFromComponentValidation` |

### Native probes pending for the server quality review

**Tooling POST with a valid DML body.** On the reviewed base, the v68 request
below returned 200 and created one Account. The existing child-alias capture
returns 405 at v67 and v68. Salesforce's [Tooling REST resource guide][tooling-methods]
lists GET for executeAnonymous. Local host tests such as
`TestJSONDateAPI68HostRoutes` require POST execution on the same resource.
Capture the ordinary POST below at v67 and v68 before reconciling the
Salesforce route with the local POST contract.

```http
POST /services/data/v68.0/tooling/executeAnonymous
Content-Type: application/json

{"anonymousBody":"insert new Account(Name='Method routing probe');"}
```

In a clean scratch org, run this Apex before and after each POST. Record the
HTTP status, Allow header, response body, and both counts. Repeat with the
v67 path.

```apex
System.debug([SELECT COUNT() FROM Account WHERE Name = 'Method routing probe']);
```

After recording the POST outcomes, send this Tooling GET from an authenticated
REST client. Repeat with the v67 path and run the same Apex count before and
after each GET.

```http
GET /services/data/v68.0/tooling/executeAnonymous?anonymousBody=insert+new+Account%28Name%3D%27Method+routing+probe%27%29%3B
```

**Deep SOQL alternate projections.** The base returned an unsupported-version
404 for both alternate projections at v64. Existing assertions in
`TestRESTAPIWindowUncapturedQueryShapes` require those 404s.
The [SOQL relationship limit][relationship-limits] documents the v58 depth
expansion. Run the following probe in an authorized Developer scratch org
with Account, Contact, Asset, WorkOrder, and WorkOrderLineItem available.
Use the same seed for all nine requests. The Apex callout requires a session
with API access and authorization to call the scratch org's own endpoint.

```apex
String original = 'SELECT Name,(SELECT LastName,(SELECT AssetLevel,(SELECT Description,(SELECT LineItemNumber FROM WorkOrderLineItems) FROM WorkOrders) FROM Assets) FROM Contacts) FROM Account LIMIT 1';
List<String> queries = new List<String>{
    original,
    original.replace('SELECT Name,', 'SELECT Industry,'),
    original.replace('SELECT LastName,', 'SELECT FirstName,')
};
for (String version : new List<String>{'57.0', '58.0', '64.0'}) {
    for (String query : queries) {
        HttpRequest request = new HttpRequest();
        request.setEndpoint(URL.getOrgDomainUrl().toExternalForm() +
            '/services/data/v' + version + '/query?q=' +
            EncodingUtil.urlEncode(query, 'UTF-8'));
        request.setMethod('GET');
        request.setHeader('Authorization', 'Bearer ' + UserInfo.getSessionId());
        request.setHeader('Content-Type', 'application/json');
        HttpResponse response = new Http().send(request);
        System.debug(version + ' ' + query + ' ' + response.getStatusCode() + ' ' + response.getBody());
    }
}
```

You can also send the same GET requests from an authenticated REST client
with `Content-Type: application/json`. Record the status, error code, and
projected field names in each normalized response. The
[checked-in original projection](../../internal/server/testdata/conformance/rest-api-window/query.soql)
provides the baseline query.

[tooling-methods]: https://developer.salesforce.com/docs/platform/api-tooling/guide/intro-rest-resources.html
[relationship-limits]: https://developer.salesforce.com/docs/platform/salesforce-soql-sosl/guide/sforce-api-calls-soql-relationships-query-limits.html

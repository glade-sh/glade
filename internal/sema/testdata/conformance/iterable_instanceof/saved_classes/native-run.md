# Saved Apex class Iterable comparisons

Salesforce observations were recorded from 2026-12-01 21:12:46 UTC through 2026-12-01 21:42:25 UTC in one fresh Developer scratch org. Both routes ran at each source API from 60.0 through 68.0. Each of the 468 source, route and API combinations has two independently submitted observations.

## Sources and requests

The columns in `cases.tsv` fill the MEMBERS, SETUP and EXPRESSION slots in the Apex templates. Each subject had a unique synthetic name for its case, API, route and repetition. On the saved-test route, SavedTest.cls.in contains the expression and test method. On the saved-class route, SavedClass.cls.in contains the expression and Caller.cls.in calls its ordinary static method from a test.

Each subject was saved by a separate JSON POST to `/services/data/v<api>/tooling/sobjects/ApexClass` with Name, Body and ApiVersion. After an ordinary class saved, its caller was independently saved at the same version. A Tooling query verified the persisted ApiVersion for every accepted class and caller. HTTP 400 records the compiler response and ends that probe.

For each accepted subject, a separate POST to `tooling/runTestsSynchronous` at the same API selected the single method observe with RunSpecifiedTests and skipCodeCoverage. OBSERVE expands to `System.assert(false, 'OBS=' + result);` to transport the Boolean in the returned failure. In the known-good control it expands to `System.assert(result);`. The controls passed on both routes at every API in both repetitions.

## Evidence

Each original row of `org.tsv` includes the observed outcome, HTTP status for each request, response Content-Type and scrubbed JSON bodies. A dash marks an unreached request. Save errors retain message, errorCode and fields. Test responses retain the test and failure counts, names, methods, error text and stack position. The two repetitions agree after normalization.

Synthetic names are rendered as Probe and Caller throughout. Created record IDs are rendered as `<id>`. Response fields for execution time, identifiers, coverage and logging were omitted, as were volatile dates, request IDs, limit counters, cookies and transport headers. Both repetitions use the same source templates with fresh class names and independent saves and invocations.

The scratch org was deleted after capture. Independent Dev Hub queries found no matching ActiveScratchOrg and confirmed Deleted on its ScratchOrgInfo record.

## API 50.0 through 68.0 follow-up

From 2026-12-04 07:57:03 UTC through 08:44:50 UTC, Salesforce CLI 2.159.7 captured all 26 cases on both saved routes in one fresh Developer scratch org with no namespace. Each repetition had its own subject and, for the ordinary-class route, its own caller. The capture deployed the original Apex templates at each of the 19 source API versions in turn. A query of `ApexClass.ApiVersion` verified each successful class and caller at that version.

Each failed component retained its compiler diagnostic. The capture removed failed components from that version's deployment and submitted each accepted test class separately for synchronous execution of its single observe method. There were 644 subject save failures and 1,332 test executions. All 76 known-good controls passed. The scratch deletion succeeded and a subsequent org lookup confirmed its removal.

The 1,976 new observations occupy lines 938–2913 of `org.tsv`. They use repetitions 1 and 2 at APIs 50–59 and repetitions 3 and 4 at APIs 60–68. The HTTP columns contain dashes for these CLI observations. The save and caller bodies retain the deployment component's name, success flag and diagnostic details. For a successful component, `ApiVersion` comes from the version query. A failed dependency can produce a caller diagnostic in the same deployment. A dash in the test body means the class never ran. For executed tests, the body retains the class, method, outcome, message and stack position. Synthetic names are normalized to Probe and Caller as in the original capture.

Both independent observations agreed for every case. On both routes, `Set<String>` first matched `Iterable<String>` and `Iterable<Object>` at API 58. The nested `List<Sub>` comparison against `Iterable<Base>` returned true through API 59 and failed to save from API 60. All 468 outcomes previously captured at APIs 60–68 agreed with the follow-up.

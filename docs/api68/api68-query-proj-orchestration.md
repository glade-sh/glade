# API 68: background orchestration starts from Apex

Base: `campaign/rolling-050b` (050b). Paths are relative to
`internal/apextest/testdata/conformance/`. The rules are stated on
semantic facts (flow graph, entry route, namespace, API) and are derived
only from native rows in committed `org.tsv` files. Product code holds no
fingerprint, fixture path, hash table or fixture class name. A shape no
native row shows keeps the 050b behavior and is pinned by a test.

Citation format: `NATIVE <behavior> <path>/org.tsv:<line> <route> <api>`.
`istest` is a saved isolated Apex test; `anonymous` is Execute Anonymous.
`query_projection_orchestration/org.tsv` holds the 249 orchestration rows
of the 2026-12-17 capture (`capreq-api68-query-proj`); its Salesforce
record ids are replaced by stable `<id:Object:N>` placeholders.

## O1. Startable background orchestration

`Flow.Interview.createInterview` and `start()` support an active Orchestrator
at metadata API 62.0. Its start connects directly to its only stage and has
no trigger, object, filter, formula or schedule. The stage contains one
unconditional `stepBackground` step. Its deployed API 62.0 autolaunched
child enters a duration wait directly. Both flows use
`SystemModeWithoutSharing`. The parent has no output declarations.
The child status, wait duration, event connector, label expression and
an unconnected parent decision can vary.

The caller is unpackaged at API 50–68. It runs in an isolated saved test
(SeeAllData off) outside `System.runAs`, or in the top-level Execute
Anonymous body. Neither route runs in async or trigger context. Both
creation and start check this context. Each successful start needs a fresh
receiver. Starts during test setup are covered at APIs 62, 67 and 68.

- NATIVE start-control query_projection_orchestration/org.tsv:2 istest 53.0
- NATIVE start-early-API query_projection_orchestration/org.tsv:34 istest 50.0
- NATIVE start-with-decision query_projection_orchestration/org.tsv:37 istest 53.0
- NATIVE start-draft-obsolete-child query_projection_orchestration/org.tsv:53 istest 53.0
- NATIVE start-label-expression query_projection_orchestration/org.tsv:69 istest 53.0
- NATIVE start-single query_projection_orchestration/org.tsv:101 istest 53.0
- NATIVE create-only query_projection_orchestration/org.tsv:117 istest 53.0
- NATIVE start-split-helper query_projection_orchestration/org.tsv:133 istest 53.0
- NATIVE start-local-arguments query_projection_orchestration/org.tsv:149 istest 53.0
- NATIVE start-input query_projection_orchestration/org.tsv:165 istest 53.0
- NATIVE start-empty-namespace query_projection_orchestration/org.tsv:181 istest 53.0
- NATIVE start-wait-variants query_projection_orchestration/org.tsv:197 istest 53.0
- NATIVE start-anonymous query_projection_orchestration/org.tsv:232 anonymous 50.0
- NATIVE start-anonymous query_projection_orchestration/org.tsv:250 anonymous 68.0

A started receiver returns null for an undeclared variable. An unstarted one keeps
`Interview not started` (local contract in
`internal/vm/platform_passive_members.go`).

These cases retain the 050b `Invalid type` outcome.

- The API falls below 50 or the namespace is nonempty.
- The parent is inactive, has multiple stages or steps, declares an output
  or uses filters, formulas, record triggers or interactive steps.
- The start connector is missing or passes through another element.
- A flow uses another metadata API or sharing mode. The child is missing
  or starts without a duration wait.
- The caller uses SeeAllData, runAs, a trigger or its handler, a saved
  non-test class invoked from anonymous Apex, a future method or a subflow.
- A caller reuses a started receiver at an API other than 62, 67 or 68.
- An isolated test starts an orchestration in setup at another API.

A startable orchestration
is not listed twice in FlowDefinitionView or FlowVersionView and does not
make a database depend on its project (`internal/gladecli/db_command.go`,
`startableOrchestrationRule`).

## O2. Rows written by a start

`orchestrationStartObjects` selects the rows per start by route.

| Route | API | Rows |
| --- | --- | --- |
| isolated saved test | 53–68 | one instance, stage and step, kept for the test |
| Execute Anonymous | 53–68 | one instance, visible only in the starting transaction |
| Execute Anonymous | 62, 67, 68 | one additional stage and step per start in the same transaction; after the request succeeds its instance, stage and step rows remain as ordinary rows. Every later read sees them, whatever its query shape or API (`orchestration_committed_rows/org.tsv:5-7`, `orchestration_committed_reads/org.tsv:2-6`) |
| Execute Anonymous | 50–52 | no rows. An instance read after a start reports `sObject type 'FlowOrchestrationInstance' is not supported.` |
| isolated saved test | 50–52 | no rows, preserving the base read behavior |

The early read error applies to ordinary default-access SOQL in the
starting anonymous body. Inline SOQL, `Database.countQuery` and
`Database.query` use the same object availability check. Reads before
the start and saved-class reads retain their prior behavior.

- NATIVE rows-inst-stage-step query_projection_orchestration/org.tsv:85 istest 53.0
- NATIVE rows-anonymous-transaction query_projection_orchestration/org.tsv:235 anonymous 53.0
- NATIVE rows-anonymous-transaction query_projection_orchestration/org.tsv:250 anonymous 68.0
- NATIVE anonymous-instance-read query_projection_orchestration/org.tsv:232 anonymous 50.0
- NATIVE anonymous-instance-read query_projection_orchestration/org.tsv:233 anonymous 51.0
- NATIVE anonymous-instance-read query_projection_orchestration/org.tsv:234 anonymous 52.0
- NATIVE step_delta orchestration_start_observations/org.tsv:2 anonymous 62.0
- NATIVE step_delta orchestration_start_observations/org.tsv:3 anonymous 67.0
- NATIVE step_delta orchestration_start_observations/org.tsv:4 anonymous 68.0
- NATIVE CommittedReadShapes orchestration_committed_reads/org.tsv:2 anonymous 62.0
- NATIVE CommittedReadShapes orchestration_committed_reads/org.tsv:3 anonymous 67.0
- NATIVE CommittedReadShapes orchestration_committed_reads/org.tsv:4 anonymous 68.0
- NATIVE CommittedReadAdjacentApi orchestration_committed_reads/org.tsv:5 anonymous 63.0
- NATIVE CommittedReadAdjacentApi orchestration_committed_reads/org.tsv:6 anonymous 66.0
- NATIVE AnonStageRead orchestration_links/org.tsv:11 anonymous 62.0
- NATIVE AnonStageRead orchestration_links/org.tsv:12 anonymous 67.0
- NATIVE AnonStageRead orchestration_links/org.tsv:13 anonymous 68.0
- NATIVE AnonStepLinkSplit orchestration_committed_rows/org.tsv:2 anonymous 62.0
- NATIVE AnonStepLinkSplit orchestration_committed_rows/org.tsv:3 anonymous 67.0
- NATIVE AnonStepLinkSplit orchestration_committed_rows/org.tsv:4 anonymous 68.0
- NATIVE AnonCommittedRows orchestration_committed_rows/org.tsv:5 anonymous 62.0
- NATIVE AnonCommittedRows orchestration_committed_rows/org.tsv:6 anonymous 67.0
- NATIVE AnonCommittedRows orchestration_committed_rows/org.tsv:7 anonymous 68.0

AnonStageRead ran at 62.0, 67.0 and 68.0 in one org. Each successful run
counted 2, 4 and 6 stage rows, so a successful request keeps the stage
rows its starts wrote. AnonCommittedRows ran the same way and counted
instances, stages, stages linked to a returned instance, and steps
before its starts. All four counts grew by two per earlier run, so a
successful request keeps its instance and step rows too, and its stages
still link to live instances. AnonStepLinkSplit shows each anonymous
start sets both step links and the stage's instance link. Glade keeps
all three rows at 62, 67 and 68. No row reads rows after a failed
request or after a start at another API. Those rows are removed when
the request ends.

The saved readers at `nulls_order_orchestration_workitem_related/org.tsv:2,4`
used existing steps. Their API versions do not identify the start request.
The database test seeds those controls separately and checks that a later
request still sees those steps plus the committed steps of a start at
62, 67 or 68. Starts at other APIs write no durable row, so a later
instance read there continues to report an unsupported object in a
sparse database and zero in an empty project org.

## Runtime observations at APIs 62, 67 and 68

The six probes in `orchestration_runtime` use the O1 graph and default
Apex access. The saved probes are complete, isolated test classes. They
assert the previous local results. For failed probes the exception and
actual value identify the native outcome.

| Operation | Result |
| --- | --- |
| Filter steps after two fresh starts in a saved test | Zero steps have both relationships null. The stored instance ID participates in ordinary SOQL filtering. |
| Read step IDs after those starts | The default inline query returns two rows. Other projections of newly started steps, explicit access modes and dynamic projections retain the unavailable-type error. |
| Start the same receiver again in a saved test | The second call throws `System.FlowException` with `Interview already started.` before another write. The native failure precedes the count assertion. |
| Read the parent input-only string after start | `getVariableValue` returns null even with a supplied value. |
| Start twice in `@TestSetup`, then read both step relationships in the test | The method sees two steps. The first null assertion reports an orchestration instance ID. The stage ID assertion never runs. |
| Start twice in Execute Anonymous | The stage count increases by two in that transaction. |

The four probes in `orchestration_links` use the same graph.

| Operation | Result |
| --- | --- |
| Count step links after two starts in a saved test | Both steps carry an instance ID and a stage ID. |
| Start twice in `@TestSetup`, then read step stage IDs in the test | Both steps carry a stage ID. |
| Catch the second start in a saved test, then count rows | `Interview already started.` with one instance, stage and step. |
| Start twice in Execute Anonymous, read stages, count unlinked rows, start the first receiver again | Every new stage has an instance ID, no new step lacks both links, and the second start raises `System.FlowException: Interview already started.` |

Each start writes its own instance ID and stage ID to its step, in saved
tests, test setup and Execute Anonymous. An anonymous start also writes
its instance ID to its stage. No saved row reads the stage's instance
link, so saved-test stages leave it null. The links travel with the
records into the test method. The projection restriction applies to
steps created in the current transaction, in both routes. A second
start of one receiver raises `FlowException` before any write in both
routes. Existing records keep their fields.

- NATIVE StepFilter orchestration_runtime/org.tsv:2 istest 62.0
- NATIVE StepFilter orchestration_runtime/org.tsv:3 istest 67.0
- NATIVE StepFilter orchestration_runtime/org.tsv:4 istest 68.0
- NATIVE StepRead orchestration_runtime/org.tsv:5 istest 62.0
- NATIVE StepRead orchestration_runtime/org.tsv:6 istest 67.0
- NATIVE StepRead orchestration_runtime/org.tsv:7 istest 68.0
- NATIVE RepeatStart orchestration_runtime/org.tsv:8 istest 62.0
- NATIVE RepeatStart orchestration_runtime/org.tsv:9 istest 67.0
- NATIVE RepeatStart orchestration_runtime/org.tsv:10 istest 68.0
- NATIVE InputRead orchestration_runtime/org.tsv:11 istest 62.0
- NATIVE InputRead orchestration_runtime/org.tsv:12 istest 67.0
- NATIVE InputRead orchestration_runtime/org.tsv:13 istest 68.0
- NATIVE SetupStart orchestration_runtime/org.tsv:14 istest 62.0
- NATIVE SetupStart orchestration_runtime/org.tsv:15 istest 67.0
- NATIVE SetupStart orchestration_runtime/org.tsv:16 istest 68.0
- NATIVE StageDelta orchestration_runtime/org.tsv:17 anonymous 62.0
- NATIVE StageDelta orchestration_runtime/org.tsv:18 anonymous 67.0
- NATIVE StageDelta orchestration_runtime/org.tsv:19 anonymous 68.0
- NATIVE StepLinkSplit orchestration_links/org.tsv:2 istest 62.0
- NATIVE StepLinkSplit orchestration_links/org.tsv:3 istest 67.0
- NATIVE StepLinkSplit orchestration_links/org.tsv:4 istest 68.0
- NATIVE SetupStageLink orchestration_links/org.tsv:5 istest 62.0
- NATIVE SetupStageLink orchestration_links/org.tsv:6 istest 67.0
- NATIVE SetupStageLink orchestration_links/org.tsv:7 istest 68.0
- NATIVE RepeatResidue orchestration_links/org.tsv:8 istest 62.0
- NATIVE RepeatResidue orchestration_links/org.tsv:9 istest 67.0
- NATIVE RepeatResidue orchestration_links/org.tsv:10 istest 68.0
- NATIVE AnonStageRead orchestration_links/org.tsv:11 anonymous 62.0
- NATIVE AnonStageRead orchestration_links/org.tsv:12 anonymous 67.0
- NATIVE AnonStageRead orchestration_links/org.tsv:13 anonymous 68.0

## Saved probe compilation

The five saved probes in `orchestration_start_observations` supplied
statements without a class declaration. Salesforce rejected each at
its first token. For unpackaged ApexClass metadata at APIs 62, 67 and 68,
the index reports the leading name when the parser accepted statements
but found no declaration. Empty files, triggers, anonymous bodies, other
APIs and declarations with method bodies keep their existing parser behavior.

- NATIVE restart orchestration_start_observations/org.tsv:5 istest 62.0
- NATIVE restart orchestration_start_observations/org.tsv:6 istest 67.0
- NATIVE restart orchestration_start_observations/org.tsv:7 istest 68.0
- NATIVE step_links orchestration_start_observations/org.tsv:8 istest 62.0
- NATIVE step_links orchestration_start_observations/org.tsv:9 istest 67.0
- NATIVE step_links orchestration_start_observations/org.tsv:10 istest 68.0
- NATIVE no_wait orchestration_start_observations/org.tsv:11 istest 62.0
- NATIVE no_wait orchestration_start_observations/org.tsv:12 istest 67.0
- NATIVE no_wait orchestration_start_observations/org.tsv:13 istest 68.0
- NATIVE run_as orchestration_start_observations/org.tsv:14 istest 62.0
- NATIVE run_as orchestration_start_observations/org.tsv:15 istest 67.0
- NATIVE run_as orchestration_start_observations/org.tsv:16 istest 68.0
- NATIVE output_value orchestration_start_observations/org.tsv:17 istest 62.0
- NATIVE output_value orchestration_start_observations/org.tsv:18 istest 67.0
- NATIVE output_value orchestration_start_observations/org.tsv:19 istest 68.0

These diagnostics establish no runtime results. Separate tests wrap the
statements in valid methods. Receiver reuse follows the later runtime rows.
A child without a wait, a parent with an output and a call in
`System.runAs` still fail at creation. A query for both links in the
starting method still fails when it projects a newly generated step.

## Not decided by the captures

| Question | Deciding capture |
| --- | --- |
| Interview status, parent outputs and same-method link projections | independent reads of each value after start |
| The stage's instance link in a saved test | a saved count of stages with a null `OrchestrationInstanceId` after two starts |
| Anonymous step reads that project fields | a step `SELECT Id` and `SELECT StageInstanceId` after an anonymous start |
| Saved instance reads at 50–52 | a saved-test count query at 50.0 |
| Committed rows of a start at an API other than 62, 67 and 68, and rows after a failed request | an anonymous start, then a count of each object in a second request |
| Rows after a caught anonymous repeat start (HEAD: no row written by the repeat) | `flow-anonymous-link-split` |
| Committed rows read at an uncaptured reader API (63, 66) | `flow-anonymous-reader-api` |
| Rows after `Database.rollback` to a savepoint taken before an anonymous start | a savepoint, a start, a rollback, then counts in a second request |
| A child without a wait and a start inside `System.runAs` | valid saved methods for each variant |
| Anonymous counts after a second `start()` and reuse at other APIs | catch the exception before querying the three counts |
| Subflow, start filter, filter formula, committed-write route | the same start with each of those shapes, one per row |
| Saved non-test starts: `QP_flow_helper` (org.tsv:213) was recorded as `istest`, not as the requested saved non-test class | the helper invoked from anonymous Apex in a non-test class at 50.0 and 68.0 |
| SeeAllData tests and trigger handlers | the start from a SeeAllData test and from a class an after-insert trigger calls |
| Flow metadata versions other than 62.0, a missing child, a start reaching the stage through a decision | the start with each shape, one per row |

## Regression coverage

| Test (`internal/apextest` unless noted) | Rule |
| --- | --- |
| `TestOrchestrationRuntimeObservations`, `TestOrchestrationLinkObservations`, `TestOrchestrationCommittedRowObservations`, `TestOrchestrationStepIdentityScope`, `TestOrchestrationSetupScope`, `TestOrchestrationAnonymousStartScope` | All 36 runtime observations, step and stage links, committed anonymous rows, setup, query modes and adjacent APIs |
| `TestOrchestrationStartObservations`, `internal/typesys` `TestSavedClassDeclarationRequired` | All 18 native observations and saved-class diagnostic boundaries |
| `TestBackgroundOrchestrationUnobservedOperations`, `TestOrchestrationAnonymousReadScope` | Wrapped probes and the scope of the early query error |
| `TestSavedBackgroundOrchestrationStarts`, `TestBackgroundOrchestrationNativeShapes` | O1, O2, started receiver; API 49, namespace, filter, formula, interactive, inactive, `@future`, SeeAllData, missing child, metadata 50, decision before the stage, second start, no rows below 53 |
| `TestBackgroundOrchestrationStartFromTriggerStaysUnavailable`, `TestBackgroundOrchestrationStartFromTriggerHandlerStaysUnavailable` | O1 boundary: a start under a trigger, directly or through a handler, keeps `Invalid type` |
| `TestOrchestrationInterviewNativeConformance`, `TestBackgroundOrchestrationPreservesFlowCatalog` | O1 anonymous at 50–68 and saved non-test boundary; O2 per-route rows, `--db` persistence, step controls |
| `internal/server` `TestOrchestrationStartToolingExecuteAnonymousCommitsRows` | O1 Tooling executeAnonymous; O2 kept instances, stages and steps after success at 62, 67, 68, with stages linked to live instances; nothing kept after a failed request or at 66 |
| `internal/automation` `TestOrchestrationRequiresUnconditionalBackgroundStep`, `TestBackgroundOrchestrationKeepsSubflowUnavailable`, `TestBackgroundRegistrationPreservesPausedInterview`, `TestProcessBuilderKeepsOrchestrationTargetWithoutSource` | O1 registration conditions, start connector, metadata version |
| `internal/gladecli` `TestLegacyFileBackedFlowIgnoresStartableOrchestration` | db reopen |

Capture requests: `docs/api68/api68-query-proj-orchestration-capture-requests.tsv`.

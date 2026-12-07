# Case saves with no active assignment rule

The four named methods in the [owned fixture project](../../../internal/apextest/testdata/conformance/assignment_save_user_routes/project) request the default assignment rule. The Case trigger observes before-update and after-update batches. Its rejection condition requires an owner change. The queue, both triggers and both Apex classes were deployed to a fresh Developer scratch org. The `assignmentRules` directory was omitted, matching the project inputs documented in [the assignment-save grid comparison](../assignment_save_grid_r3/native-run.md). A query of `AssignmentRule` for active Case rules returned zero rows.

## Salesforce capture

Salesforce ran all four methods at each integer API from 50.0 through 68.0 on December 2, 2026 (05:39–05:46 UTC). The 50.0–56.0 captures were repeated to retain the exact JSON text. Their decoded payloads agreed on both runs. After capture, deletion of the scratch org was verified against the same Dev Hub allocation queried before deployment.

For each API, the project source API version and both class and trigger metadata versions were set to that API. From the versioned project, the capture ran `sf project deploy start --source-dir force-app` and `sf apex run test --synchronous --result-format json` with an explicit target and the same `--api-version` on both commands. Four `--tests` selectors selected the methods below from `AssignmentSaveObservationTest`. Each method intentionally raises `System.AssertException`. The value column of [org.tsv](../../../internal/apextest/testdata/conformance/assignment_save_user_routes/without_active_rule/org.tsv) is the assertion message after its method-specific `ASSIGN_SAVE|` prefix and method name.

| Method | Rows stored | Update-trigger observations |
| --- | ---: | --- |
| Case_insert_userstatement_chunk | 401 | None |
| Case_insert_userdatabase_before_partial | 3 | None |
| Case_update_userdatabase_chunk | 401 | Before and after for batches of 200, 200 and 1 |
| Case_update_userdatabase_before_partial | 3 | Before and after for one batch of 3 |

The original saves all succeed. Every update event sees zero owner changes. The active-rule controls in the fixture’s `api62/istest/org.tsv` and `api67/istest/org.tsv`, lines 8, 25, 29 and 30, preserve the queue assignments, validation errors and survivor retries observed with the rule deployed.

## Glade comparison

At `481bd978734143cf23a5b74ae4d25d65e2d151eb`, Glade ran the same four named methods against a copy of the project at each captured API with the same assignment-rule files omitted. Each `glade test` run selected the four methods via `--filter` and used `--no-serve --no-cache --parallelism 1 --json`. All 76 observations differed only in `events`. Glade recorded six extra events for each 401-row save and two extra events for each three-row save. With the missing-default check applied to Case, the complete assertion payloads matched the captured Salesforce text for all 76 observations, including key order.

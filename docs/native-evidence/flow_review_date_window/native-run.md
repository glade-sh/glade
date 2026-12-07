# Before-save review date window

Captured on 2026-11-30 UTC in a fresh Developer Edition scratch org. Project, Apex class, Flow and request API versions were 62.0, 67.0 and 68.0. The test user had Account create, read and edit access and read and edit access to the owned Date field `ReviewDate__c`. The probe used fresh synthetic Accounts and the same user throughout. The Decision has no user operand.

The deployed `Review_Window` flow ran before save on create and update. The trace assignment copied the reference (`$Flow.CurrentDate`), the formula cutoff (`$Flow.CurrentDate + 365`), and the candidate (`$Record.ReviewDate__c`) to three Date variables. The Decision compared the field directly with the formula using GreaterThan. The matched branch raised the field-level Custom Error. The default branch ended the interview.

Each offset used a fresh Account seeded with the Apex reference date. The probe updated a sparse Account using `Database.update(edited, false)`, recorded all errors, and queried the stored date. Named tests used `sf apex run test --tests ReviewWindowTest.observe`. The anonymous probes used the same method body with `sf apex run --file`. Each API had four active-flow updates and four flow-disabled updates on each route. The active-version count was checked through the Tooling API. Named disabled controls used the draft before activation. Anonymous disabled controls used the same field and zero active versions after deactivation.

The reference, cutoff, candidate and rule outcome in `org.tsv` come from Workflow FINEST log events between the update marker and the SaveResult for that row. Seed inserts ran their own interviews. Disabled controls use a dash for the absent interview. The stored value comes from SOQL after DML.

The active flow accepted November 29 and November 30, 2027. December 1, 2027 and August 26, 2029 returned the field-specific error and retained November 30, 2026. All four disabled controls persisted the proposed date. A successful update at +1000 days requires a different flow condition or configuration from this synthetic case.

At `e15f33b0d4587649bac58b319829bd2ef8fb708f` the named active-flow probe stopped at the seed insert with `dml: flow assignment TraceDates has unsupported value` at all three APIs.

At API 67.0, a second active flow version removed the trace assignment and its three variables. Its Decision, formula, Custom Error and start settings were identical. Both native routes returned the same four outcomes. The DecisionOnly rows record the rule detail directly. On the pinned named route this version saved all four updates, including +366 and +1000.

A follow-up at API 67.0 replaced the DecisionOnly formula with the blank Account field `CutoffDate__c`. A record with a blank candidate could be inserted and updated with a blank candidate. Setting a populated Date, including the current day, raised the field-specific error and left the candidate blank. The named Apex test asserted those outcomes and the anonymous run logged all four rows. Both routes also asserted that the scalar update's SaveResult kept the input record ID.

[Native rows and synthetic project](../../../internal/apextest/testdata/conformance/flow_review_date_window)

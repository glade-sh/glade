# Case saves without a default assignment rule

On 2026-12-02 between 03:42 and 03:52 UTC, Salesforce ran the named methods
in the [case table](../../../internal/apextest/testdata/conformance/assignment_save_without_default/cases.tsv) in a fresh Developer Edition scratch org. Each method ran at
each integer API version from 50.0 through 68.0.

For each fixture and version, the deployment used its existing `project`
directory with the Case and Lead assignment-rule metadata omitted. Both
classes, both triggers and the queue were included. The project source
version, component metadata versions, Metadata API deployment and synchronous
Apex test request all used the listed version. Each deployment succeeded.
Queries confirmed zero active Case assignment rules and the presence of
`AssignmentSaveQueue`. At 68.0 the two ApexClass and two ApexTrigger records
also reported version 68.0. The scratch org was deleted and its absence from
the Dev Hub's active scratch orgs was verified.

Each [native row](../../../internal/apextest/testdata/conformance/assignment_save_without_default/org.tsv) contains the verbatim JSON following
`System.AssertException: Assertion Failed: ASSIGN_SAVE|<method>|`.
The edge fixture observes both inserts and updates. With the default header
enabled, it observes the original save and any retry caused by an outer
row error. An explicit unknown rule ID still produces the extra update
events. The routes fixture observes updates only and records zero events
for both 401-Case inserts. The existing fixtures' API 62.0 and 67.0
captures cover the same Apex with active assignment rules.

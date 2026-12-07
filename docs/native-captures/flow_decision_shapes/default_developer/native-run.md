# Contact field access in Developer Edition

On 2026-12-02 UTC, a fresh Developer Edition scratch org received the
companion metadata from the flow decision shapes fixture. The flow metadata retained its
declared version, and the deployed permission set had no assignment.

The test and helper classes were deployed in pairs at source APIs 50.0
through 68.0, with version suffixes on their names so each pair could run in
the same org. Each named test ran method `t2`. The table preserves the
exception type and full message returned by Salesforce, including all five
observation lines through API 66.0. The Dev Hub confirmed the scratch org
was deleted.

The API 67.0 and 68.0 results also match the original fixture captures at
`012d4c2630e18f147f3c0c198d63ba8c10631680`,
`grid-retriage-int6/chunks/chunk-04.jsonl`, lines 4812–4813.

Fixture and native observations are under
`internal/apextest/testdata/conformance/flow_decision_shapes`.

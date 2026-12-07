# Knowledge entity picklist describe capture

Captured 2026-11-24 using Salesforce CLI 2.159.7 and the campaign capture-v7
runner. Two fresh Developer scratch orgs were created with a 30-day duration
and deleted and verified gone after capture. The enabled definition used the
`Knowledge` feature and `knowledgeSettings.enableKnowledge`; the control used
no features or settings. Both ran the same anonymous Apex probe at API versions
57.0, 58.0, 59.0 and 68.0. All executions compiled and succeeded with no DML.
The script's default duration was overridden to 30 days for these runs.

The probe describes every field in the previous broad catalog that contained one
of the six requested values. It reports only those six values, with label,
active and default facets; `NO_OBJECT` means the org did not expose that object.
The rows are in `internal/storage/testdata/knowledge_entity_picklists/org.tsv`.
The result is specific to these Developer shapes: some fields were absent, and
some exposed fields did not include the requested values even with Knowledge.

## Version and route follow-up

On 2026-11-24 UTC, three fresh 30-day Developer scratch orgs supplied a
version sweep: Knowledge plus `knowledgeSettings.enableKnowledge`, a control
with no features or settings, and MultiCurrency alone. Each org was deleted and
its deletion verified. The same anonymous probe ran at each API 50.0 through
68.0. The additional rows are appended to
`internal/storage/testdata/knowledge_entity_picklists/org.tsv`.

The REST describe endpoint was also called at every API for the same fields.
Those observations, including 404 object responses, are in
`internal/storage/testdata/knowledge_entity_picklist_rest/org.tsv`. Selected
REST describes in the Knowledge org were repeated three times, in
`internal/storage/testdata/knowledge_entity_picklist_rest_repeat/org.tsv`.
REST and Apex are distinct routes: for example, the REST MacroInstruction
picklist listed `Tab.Knowledge__kav` while the anonymous Apex probe did not.
The first REST sweep listed additional values for AIInsightValue at 57.0;
all three later REST repeats at the same version returned none. Those repeats
followed deployment of the three synthetic Apex test classes described below;
no object metadata was deployed. The 59.0 anonymous Apex row listed those
values, while the 59.0 REST sweep and repeats returned none. The varying and route-specific results are retained as observed;
they do not establish a deterministic rule for those entries.

In the Knowledge org, three deployed synthetic test classes, compiled at 62.0,
67.0 and 68.0 respectively, asserted null labels on the ListView and RecordType
entries and a `Knowledge` label on ObjectPermissions. Each test passed. The
results and synthetic source are in
`internal/storage/testdata/knowledge_picklist_test_route/`.

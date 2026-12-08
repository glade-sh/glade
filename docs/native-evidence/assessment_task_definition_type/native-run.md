# AssessmentTask inserts with a linked definition

[Fixture and native rows](../../../internal/apextest/testdata/conformance/assessment_task_definition_type)

Captured on 2026-11-30 UTC in a fresh Enterprise scratch org. The scratch
definition enabled `EinsteinVisits` and `retailExecutionSettings.enableRetailExecution`.
Describe showed active `Other` and `InventoryCheck` values on both type fields.
The synthetic Visit used a saved Location of type Site as its PlaceId and a
planned start time. The implicit and explicit inserts shared both parent rows.

Deployed the two fixture classes at each source API (62.0, 67.0, 68.0), with
an API suffix on each class name so the versions could coexist. At each API,
`sf apex run` called the named probe. Its debug rows record the field flags,
SaveResult, errors and queried type after each successful insert. At each API,
`sf apex run test --synchronous` selected only the fixture's `savedTypes`
method. Shared setup ran the same probe and the selected test counted the
stored types. One test executed and passed per API.

On the pinned Glade build, the same named API 67.0 probe saved the Visit and
definition. Its implicit, definition-only, explicit-null and alternate-definition
inserts returned REQUIRED_FIELD_MISSING on TaskType. The explicit different-type
insert stored InventoryCheck. Salesforce stored the definition's value in each
of those cases. Both runtimes rejected the Visit-only control.

A second named probe enumerated the active AssessmentTask.TaskType values in
Apex. The picklist was restricted at all three APIs. Each of its eleven active
values was accepted as input and the linked definition supplied the stored
value. A value outside the list failed with INVALID_OR_NULL_FOR_RESTRICTED_PICKLIST.
The checked-in probe repeats those literal inputs so replay exercises every
captured value even if the local picklist inventory differs.

At API 67.0 the same named setup also saved Other for explicit inputs
`other`, `INVENTORYCHECK`, an empty string, one space and ` Other `.

Deleted the scratch org after capture. The Dev Hub returned zero matching
ActiveScratchOrg records after deletion.

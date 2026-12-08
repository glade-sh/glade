# Case update creating a Person Account

Salesforce capture on 2026-11-30, 15:10–15:16 UTC. Two fresh Developer
scratch orgs had Person Accounts enabled. Retrieving `Settings:Name`
confirmed `enableMiddleName=true` in one and `false` in the other.
Both had `enableNameSuffix=false`. The probe ran unmanaged in the creating
administrator's context. Class, Flow, and invocation APIs were 62.0, 67.0
and 68.0. The source project uses 67.0. Substitute the selected API in its
project and component metadata when repeating the run.

For each API, deploy the control Flow and class, then run
`sf apex run test --class-names PersonMiddleProbe --synchronous`.
Replace the control Flow with the assignment Flow and repeat after successful
deployment. Both variants look up the Account record type with IsPersonType
true. The only Flow change is the MiddleName assignment. Assertion messages
carry JSON observations out of the test transaction. The runner compares
the entire payload. A missing MiddleName key records a field absent from
describe. A null value records a queried, unpopulated field.

With middle names enabled, both the Flow and the direct put created Ada M
Sample. The control created Ada Sample. With middle names disabled from the
start, Salesforce rejected deployment of the assignment Flow. The deploy rows
in org.tsv contain the complete component diagnostic. To reach the disabled
runtime case, deploy and activate the assignment Flow with middle names
enabled, then deploy just Name.settings with enableMiddleName set to false.
Leave that Flow active and run the same class. The disabled assignment Apex
rows in org.tsv come from this sequence. The failed Case SaveResult preserved
the Case ID. It carried one CANNOT_EXECUTE_FLOW_TRIGGER error with an empty
fields list. The query returned zero people. Direct put threw before insert.
The control Flow deployed and ran successfully in the initially disabled org.

Repeat anonymous.apex against the active Flow after disabling the setting.
Only the numeric error identifier at the end of the anonymous message varies
by execution. org.tsv represents that identifier with Glade's existing
`0-0 (0)` placeholder. The test-context messages have no error ID.
Both scratch orgs were deleted and their absence from ActiveScratchOrg
was verified.

On the pinned tree e15f33b0d4587649bac58b319829bd2ef8fb708f,
`glade test --project <project> --class PersonMiddleProbe --no-cache --no-serve`
reproduced two differences at all three APIs. The disabled assignment raised
a runtime error before returning the Case SaveResult. The enabled assignment
and direct insert persisted MiddleName but returned Ada Sample for Name.
The describe, direct-put rejection, and omitted-assignment Case rows matched.

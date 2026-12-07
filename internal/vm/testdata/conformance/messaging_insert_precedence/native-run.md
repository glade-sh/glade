# Native Messaging insert precedence

Captured November 26, 2026 in a plain Developer scratch org. The declared
Apex test classes and Execute Anonymous requests used API 62.0, 67.0 and
68.0. The same org reproduced the two lookup fixture errors in
`nulls_order_standard_lookups_followup/org.tsv` at API 67.0.

The session lookup capture reports MessagingChannel as the original mixed-DML
object. The reduced probe catches the disabled channel insert before inserting
a MessagingSession with only Status. Reversing those operations or first
inserting an Account distinguishes the setup operation from ordinary record
DML. The EndUser probes compare the loaded schema defaults with an ordinary
constructor and explicit system mode. The native field error identifies
IsFullyOptedIn.

A separate scratch org with Live Message enabled reproduced the same mixed-DML
error after a successful Text channel insert, in both routes at all three APIs.

A Developer scratch org with LiveAgent and LiveMessage features and settings
enabled reproduced the existing `nulls_order_comm_subscription_usage` captures.
`NullProbe62_00.m00` and `NullProbe67_00.m00` each created the two
MessagingChannelUsage parents in the same transaction as the WhatsApp/Enhanced
channel inserts. All five lookup orderings matched the existing capture.

Reduced probes ran in saved tests and Execute Anonymous at API 62.0, 67.0,
and 68.0. They queried both Conversation/New usages after inserting them with
their channels or after inserting a PermissionSet in a separate probe with
preseeded channels. An Account insert before a two-row usage insert instead
reported MIXED_DML_OPERATION on row 0 with no fields. The saved tests used
explicit system-mode inserts. Anonymous Apex used the default access mode.

The enabled lookup fixture was replayed at API 62.0 and 67.0. The
`BusinessHoursId` probe found fewer than two available parents. The following
three queue lookups matched all five orderings. `TargetQueueId` also matched in
isolation.

At API 62.0, 67.0, and 68.0, Apex refused the `BusinessHours` insert with
`System.TypeException: DML not allowed on BusinessHours`, and the following
channel insert succeeded with or without rollback. In contrast, an Account
insert followed by rollback still led to MIXED_DML_OPERATION on the channel.
Saved test Apex and Execute Anonymous matched on these outcomes. A partial
scalar BusinessHours insert raised the same exception in both routes. A
partial list returned CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY for BusinessHours.
In both routes, a channel could be inserted afterward. A partial list with
BusinessHours between two Accounts saved both Accounts and returned the
BusinessHours error at index 1.

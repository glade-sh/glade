# Regular group membership inserts

The [synthetic project, case table, and native rows](../../../internal/apextest/testdata/conformance/group_member_insert) accompany this capture.

A fresh Developer Edition scratch org used the default settings and an empty requested feature list. The named tests used two regular public groups, local Salesforce users and the standard System Administrator and Standard User profiles. The permission controls assigned a synthetic permission set inside the test. The source, component metadata and transport used the API in each row.

| API | Anonymous capture (UTC) | Named test capture (UTC) |
| --- | --- | --- |
| 62.0 | 2026-11-30T15:14:26.428030+00:00 | 2026-11-30T15:14:55.488692+00:00 |
| 66.0 | 2026-11-30T15:14:27.875386+00:00 | 2026-11-30T15:14:43.915212+00:00 |
| 67.0 | 2026-11-30T15:14:29.259788+00:00 | 2026-11-30T15:14:34.882170+00:00 |
| 68.0 | 2026-11-30T15:14:30.776259+00:00 | 2026-11-30T15:14:23.966189+00:00 |

Run the anonymous control with `sf apex run --file direct.apex --api-version "$api"`. It asserts the group count and the exact pair count and rolls back the insert. For the named route, set the project and all component API versions, deploy with `sf project deploy start --source-dir force-app --api-version "$api"`, then run `sf apex run test --class-names ProbeMemberTest --synchronous --api-version "$api" --result-format json`. The named methods return their observed values through an intentional assertion prefixed with `MEMBER_ROW|`.

In a four-count observation, the first two counts are all links for the direct and trigger groups respectively. The next two counts add the target user's ID to each filter. A slash separates observations in execution order. On the Account route these bracket the future job, with its DML status included on failure. A status followed by one count records the insert outcome and subsequent membership query.

Groups are seeded in test setup. The User trigger inserts links synchronously. The Account update runs inside a test runAs block and sends the setup-object DML to a separate future transaction. Test.stopTest drains that job. The trigger only links users with the Standard User profile. The unchanged Account name is the no-op control.

The direct and eligible trigger inserts produced the expected links on the pinned build. The discrepancy was an extra link when Salesforce denied the executing user access to the regular group. Manage Users and its prerequisite-only control isolate the grant. The explicit data mode, sharing context and API 66/67 boundary distinguish the successful system-mode path from the denials. This capture covers existing regular groups and local user members. Nested groups, queues and delegated administration were outside the probe.

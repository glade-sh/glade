# Native Messaging DML captures

The four retained November 24–25, 2026 WorkPlanProbe67.probe pairs at APIs 50, 58, 62 and 68 show no
saved MessagingSession. The retained API 68 status control
identifies REQUIRED_FIELD_MISSING and both fields. The API 62 and 67
sweep captures include the full message before the truncated exception
field suffix. The API 50 and 58 rows verify rejection only.

The API 62 and 67 MessagingEndUser and ConversationEntry observations
come from internal/apextest/testdata/conformance/nulls_order_required_lookup/org.tsv,
using AccountId and ActorId respectively. The TSV projects the native
statement exception to status, message and fields. The local Apex test
checks that the partial insert returns the same error details.

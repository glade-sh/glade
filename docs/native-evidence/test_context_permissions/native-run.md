# Named-test DML and permission-set record types

The checked-in Apex projects exercise a change-event trigger, a queueable enqueued during batch execution, platform-event delivery at stopTest, and inserts under a user with assigned record types. The tests run with the Developer scratch definition and the saved class and trigger API at each version.

Each row preserves the native exception type and complete assertion message. The receipt column gives the source file and line. Its prefixes identify these revisions.

- C0 identifies the Salesforce terminal receipts on the oracle-fast-ledger-C0 branch at ea672133b9e83c7ff08af582d1b806ba1c3bec69.
- INT6 is the native outcome in grid-retriage-int6 at 5c5dde830e4d1d12ff5f9bb42af1484f826b1e01, under the grid-retriage-int6 directory.
- base is the visibility capture at 481bd978734143cf23a5b74ae4d25d65e2d151eb. Its observation follows the assertion prefix emitted by the fixture.

[Native observations](../../../internal/apextest/testdata/conformance/test_context_permissions/org.tsv)

## Live capture

The `live` receipts come from a Developer scratch org created on 2026-12-02. Each deployment used the checked-in project with its Apex class, trigger and project source versions set to the row’s API. The Metadata API transport used version 68.0. Each observation came from a synchronous named Apex test.

The visibility test grants Alpha and Beta through a permission set. Inserting both record types must succeed inside `System.runAs` before the test can report the record counts and the empty singleton query exceptions. This distinguishes an assignment failure from a query visibility difference.

The event tests record user-mode DML on a custom object alongside Account and system-mode controls. The direct CDC and batch projects use `Test.enableChangeDataCapture()`, so the deployment omitted the channel member. The batch deployment deactivated the previous project’s CDC trigger to isolate the batch subscriber. The platform-event rows come from the fixture that delivers at `Test.stopTest()`.

All 19 visibility versions were captured live. The direct and batch CDC tests were captured at 59, 62, 63, 64, 66, 67 and 68. Four runs overlapped archived receipts and reproduced the complete saved messages. The scratch org was created at 09:01 UTC and the Dev Hub confirmed its status was Deleted at 09:12 UTC.

[Regression test](../../../internal/apextest/test_context_permissions_native_test.go)

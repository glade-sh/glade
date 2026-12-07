# Approval lock on a missing row

On 2026-11-28 an administrator ran the probes in a Developer scratch org with `apexSettings.enableApexApprovalLockUnlock=false`. Execute Anonymous used Tooling API 61.0. The saved tests used source API 61.0 and ran synchronously without calling `Test.startTest()`.

The missing-row probes checked for zero matching rows before passing an SObject with an assigned ID to `Approval.lock`. The stored Account control inserted the record in the same transaction. Contact and Lead used `allOrNone=false`. The API 61.0 anonymous stored-Account control also ran with the preference enabled and returned `true` from `Approval.lock(record).isSuccess()`.

[Captured rows](../../../internal/vm/testdata/approval_lock_missing_row/org.tsv) · [Regression test](../../../internal/vm/default_developer_grid_native_test.go)

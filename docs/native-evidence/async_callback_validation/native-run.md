# Asynchronous Account insert validation

On 2026-11-28 a Salesforce Developer scratch org ran saved tests at source APIs 50.0 through 68.0. Each version used a separately deployed copy of the test class with its API selected by class metadata. The tagged assertions recorded 88 historical and 64 modern observations, both inside the test window and before `Test.startTest()`. They covered both access levels and a `List<SObject>` backed by either a generic list or a `List<Account>`.

Execute Anonymous controls at APIs 50.0 through 60.0 used the same callback and list shapes. SYSTEM_MODE raised SecurityException. USER_MODE produced the same result or exception as the saved test for that API and list shape. A variable declared directly as `List<Account>` failed compilation with “Argument must be of virtual sObject type.”

The anonymous runtime capture was repeated in a default Developer scratch org at APIs 50.0 through 68.0 with `sf apex run --api-version`. Each block passed one new Account in a generic or concrete backing list. The installed AsyncValidationCallback counted callbacks, and the tagged assertion recorded the result, exception, DML counters, stored row count, and callback count. The compile controls used a directly declared `List<Account>` at every captured API and an inline `List<Account>` at 60.0. The scratch orgs were deleted after capture.

[Saved test observations](../../../internal/apextest/testdata/conformance/async_callback_validation/org.tsv) · [Anonymous observations](../../../internal/apextest/testdata/conformance/async_callback_validation/anonymous/org.tsv) · [Apex test fixture](../../../internal/apextest/testdata/conformance/async_callback_validation/project/force-app/main/default/classes/AsyncValidationTest.cls)

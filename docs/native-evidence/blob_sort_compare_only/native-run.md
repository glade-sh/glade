# Sorting a Blob alongside a compareTo-only object

On 2026-11-30, a Salesforce scratch org ran this probe through Tooling API Execute Anonymous and saved `@IsTest` methods at API 67.0. The saved helper declared `compareTo(Object)` without implementing `Comparable` and failed the probe if the method was called. The API 67.0 run and the additional captures across APIs 50.0 through 68.0 give 76 observations in total. On both routes and in both input orders, `sort()` threw `System.ListException` with the message “One or more of the items in this list is not Comparable.” The helper was never called, the `finally` block ran, and the list retained its original order.

[Captured observations](../../../internal/apextest/testdata/conformance/blob_sort_compare_only/org.tsv) · [Regression test](../../../internal/apextest/blob_sort_compare_only_native_conformance_test.go)

# Sorting a Blob alongside a compareTo-only object

On 2026-11-30, a Salesforce scratch org ran this probe through Tooling API Execute Anonymous and saved `@IsTest` methods at API 67.0. The saved helper declared `compareTo(Object)` without implementing `Comparable` and failed the probe if the method was called. The four observations cover both initial list orders and record the exception, whether `finally` ran, and whether the original list elements kept their positions.

[Captured observations](../../../internal/apextest/testdata/conformance/blob_sort_compare_only/org.tsv) · [Regression test](../../../internal/apextest/blob_sort_compare_only_native_conformance_test.go)

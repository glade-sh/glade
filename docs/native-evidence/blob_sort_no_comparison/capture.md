# Sorting Blob lists that require no comparison

On 2026-11-30, a Salesforce scratch org ran this probe through Tooling API Execute Anonymous and saved `@IsTest` methods at APIs 62.0 through 68.0. The 42 observations cover a singleton Blob, a Blob followed by null, and null followed by a Blob. The native probe used `String.valueOf(list)` before and after `sort()` to record the initial and sorted columns.

[Captured observations](../../../internal/apextest/testdata/conformance/blob_sort_no_comparison/org.tsv) · [Regression test](../../../internal/apextest/blob_sort_no_comparison_native_conformance_test.go)

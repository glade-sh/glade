# Blob sort with a compareTo method

At API 67.0, Tooling `executeAnonymous` and saved `@IsTest` both called `sort()`
on a list containing a Blob and an object that declared `compareTo(Object)`
without implementing `Comparable`. In both input orders, `sort()` threw
`System.ListException` with the message “One or more of the items in this
list is not Comparable.” The helper's `compareTo` method was never called.
The `finally` block ran and the list retained its original order.

[Captured rows](../../../internal/apextest/testdata/conformance/blob_sort_compare_only/org.tsv)

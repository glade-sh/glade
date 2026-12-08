# Blob pair sort

At every API version from 50.0 through 68.0, Tooling `executeAnonymous`
and saved `@IsTest` called `sort()` on a list containing
`Blob.valueOf('b')` followed by `Blob.valueOf('a')`.

In the [original capture](../../../internal/apextest/testdata/conformance/blob_sort_pair/org.tsv), both routes terminated at `sort()`
with `System.UnexpectedException`. Neither reached the Apex catch or
observed the post-sort order.

In the [recapture](../../../internal/apextest/testdata/conformance/blob_sort_pair/recapture/org.tsv), both routes caught
`System.ListException` at every version with the message “One or more of
the items in this list is not Comparable.” These rows supersede the
original results.

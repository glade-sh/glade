# Blob sort with one non-null element

At every API version from 62.0 through 68.0, Tooling `executeAnonymous` and
saved `@IsTest` completed all three sorts successfully. A singleton Blob
stayed in place. With one Blob and one null, both input orders sorted to
`(null, Blob[1])`.

[Captured rows](../../../internal/apextest/testdata/conformance/blob_sort_no_comparison/org.tsv)

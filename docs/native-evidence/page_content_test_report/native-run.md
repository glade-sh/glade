# PageReference.getContent test reports

Captured on 2026-11-27 in Developer scratch orgs. Both routes invoked
`new PageReference('/apex/ContentProbe').getContent()` with the page absent.
The named route ran the probe method of an `@IsTest` class at each source API
listed in the TSV. Anonymous runs used their indicated API.
[Captured outcomes](../../../internal/apextest/testdata/conformance/page_content_test_report/org.tsv)

Both named runs used Salesforce CLI transport API 64.0 because the CLI result
query returned `INVALID_FIELD` at transport API 55.0. The JSON test rows carried
the bare message, and the JUnit failures omitted the `type` attribute. Both
scratch orgs were deleted.

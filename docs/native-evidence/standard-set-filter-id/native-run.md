# StandardSetController filter ID conversion

Captured on December 1, 2026 in a Salesforce Developer scratch org at API 59.0,
62.0, 67.0, and 68.0. Each source ran as Tooling executeAnonymous and inside an
isolated `@IsTest` method compiled at the same API. The terminal assertion
records the result and rolls back the synthetic data. The clean reload uses the
owned Account list view in the [replay fixtures](../../../internal/apextest/testdata/conformance/standard-set-filter-id/project/). Its filter includes one of the two
seeded rows.

The dirty query-locator cases matched for `Id.valueOf`, assignment to an `Id`
variable, and an explicit `String`. The filter ID retained the canonical
18-character value even though Salesforce rejected reloading dirty rows.

The caller-provided-list probe used the same boxed ID and String control without
mutating any fields. Both forms reported “No Visualforce context has been
established!” in executeAnonymous at all four API versions. A constructor-only
control at API 67.0 reported the same fault from inside an Apex try block and
bypassed its catch clause. The replay records these diagnostics as platform
faults.

Both forms raised `System.VisualforceException: Modified rows exist in the
records collection!` and retained the canonical ID in `@IsTest`. The API 67.0
empty-list control also failed at construction in executeAnonymous. In
`@IsTest` it returned normally and retained the canonical ID.

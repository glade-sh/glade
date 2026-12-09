# Ordinary custom object child relationships by source API

A fresh Developer scratch org ran the `custom_platform_describe` fixture's
`CustomPlatformDescribeProbeTest` at every integer API from 50.0 through 68.0.
The deployment included the fixture's `LinkProbe__c` metadata and one
version-suffixed copy of each helper and test class per API. Both classes in
each pair used the same source version. The deployment and test transport
used API 68.0.

Each test inserted one parent in test setup. The first two observations are
the full sorted lists from `describeRows` and `queryRows`. A third method
queried each distinct relationship in the existing 62.0 capture by name and
recorded the parent count or exception type. Its query loop is in
`directRows.apex`. The run collected all 57 assertion messages by 2026-12-02 05:05 UTC.
`org.tsv` retains the marker and JSON payload in their original order.
The Dev Hub confirmed deletion of the scratch org.

[Versioned observations](../../../../internal/apextest/testdata/conformance/custom_platform_describe/source_versions/org.tsv) · [Explicit query control](../../../../internal/apextest/testdata/conformance/custom_platform_describe/source_versions/directRows.apex)

A mixed-version probe inserted a `LinkProbe__c` named `probe`. An API 62.0
helper selected `Id, Name, (SELECT Id FROM ApprovalWorkItems)` from that
parent, using a lexical name bind for `getQueryLocator` and the same name in
a bind map for `getQueryLocatorWithBinds` in system mode. An API 61.0 caller
received each locator and called `iterator().hasNext()`. Both calls returned
true in saved Apex and in the test transaction.

[Mixed-version locator observations](../../../../internal/apextest/testdata/conformance/custom_platform_describe/mixed_locator/org.tsv)

On 2026-12-04, a fresh Developer scratch org repeated the 57 source-version
observations above and the mixed locator probe. Two independent deployments
used separate class names, the same class bodies, and API 68.0 transport.
Every class compiled. Each deployment ran its own Apex tests and saved
invocations. Each saved invocation batch inserted one parent and rolled back
after reading its locators. Each locator test inserted its own parent.

With the consumer at 61.0, both locator methods raised the recorded
`System.QueryException` for producers at 50.0–61.0. Producers at 62.0–68.0
returned locators with `hasNext() == true`. With the producer at 62.0, both
methods returned that result for every consumer at 50.0–68.0. Saved Apex and
`@IsTest` agreed throughout. The two passes matched exactly on all 57 source
payloads and all 148 locator observations. Each distinct input has one row.
The Dev Hub confirmed deletion of the org.

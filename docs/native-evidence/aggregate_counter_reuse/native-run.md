# SOQL aggregate counter reuse

A Salesforce Developer scratch org ran saved `@IsTest` methods and Execute Anonymous at APIs 62.0, 67.0, and 68.0. The deployed test class names append the two-digit API version to each linked class name. For example, at API 67.0 the deployed names were `AggregateCounterReuse67` and `AggregateCounterControl67`. The 12 observations cover two test methods sharing test setup, a saved test without setup, and repeated aggregate queries in Execute Anonymous.

Each route produced identical results across the three versions. The assertion
results report pairs of SOQL query and aggregate query counts.

| Route | Case | Assertion result |
| --- | --- | --- |
| Deployed Apex test | No-setup control | `AGG_CONTROL\|0,0` |
| Deployed Apex test | AggregateCounterReuse.firstMethod | `AGG_REUSE\|1,2\|0,0\|1,1\|1,2\|2,3` |
| Deployed Apex test | AggregateCounterReuse.secondMethod | `AGG_REUSE\|1,2\|0,0\|1,1\|1,2\|2,3` |
| Execute anonymous | Two inline queries followed by two dynamic queries in one transaction | `AGG_ANON\|1,2\|2,4\|3,6\|4,8` |

The setup test methods recorded counts before and after `Test.startTest()`,
after one query inside that block, after `Test.stopTest()`, and after one
further query.

[Captured observations](../../../internal/apextest/testdata/conformance/aggregate_counter_reuse/org.tsv) · [Anonymous probe](../../../internal/apextest/testdata/conformance/aggregate_counter_reuse/anonymous.apex) · [Saved tests](../../../internal/apextest/testdata/conformance/aggregate_counter_reuse/AggregateCounterReuse.cls) · [No-setup control](../../../internal/apextest/testdata/conformance/aggregate_counter_reuse/AggregateCounterControl.cls) · [Regression test](../../../internal/apextest/aggregate_counter_reuse_native_conformance_test.go)

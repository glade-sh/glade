# Salesforce aggregate query counter results

Source Apex and execute-anonymous API versions were 62.0, 67.0, and 68.0.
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

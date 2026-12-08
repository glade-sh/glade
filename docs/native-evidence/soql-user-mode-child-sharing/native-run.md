# SOQL user-mode child sharing

The Salesforce capture ran saved Apex tests across source APIs 50.0 through
68.0. The fixtures replay the observations from those tests.

- [Window and unwindowed controls](../../../internal/apextest/testdata/conformance/soql_security_q2_c14/org.tsv) cover LIMIT, LIMIT with OFFSET, and a query without either clause.
- [Child record visibility](../../../internal/apextest/testdata/conformance/soql_security_q3_c14/org.tsv) covers an inaccessible child and a child subquery with a mix of visible and inaccessible rows.

The tables use ID tokens to preserve record identity within each run.

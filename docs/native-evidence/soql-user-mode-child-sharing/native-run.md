# SOQL user-mode child sharing

The Salesforce capture ran saved Apex tests across source APIs 50.0 through
68.0. The fixtures replay the observations from those tests.

- [Window and unwindowed controls](../../../internal/apextest/testdata/conformance/soql_security_q2_c14/org.tsv) cover LIMIT, LIMIT with OFFSET, and a query without either clause.
- [Child record visibility](../../../internal/apextest/testdata/conformance/soql_security_q3_c14/org.tsv) covers an inaccessible child and a child subquery with a mix of visible and inaccessible rows.

The tables use ID tokens to preserve record identity within each run.

## NEIGHBOR PROBES

On 2026-12-07 a fresh campaign Developer scratch org ran the saved API 50.0
`Q2.visibleNulls` case. The grouped query returned only the visible records
whose field was explicitly null or omitted on insert. The ordered LIMIT 1
query returned the first visible match. The Salesforce capture exercises
query results, while the VM regression covers Glade's storage-index pruning.

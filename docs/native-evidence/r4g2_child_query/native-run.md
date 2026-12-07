# Child query access and pagination

R4G2-3 and R4G2-4 were captured in a Developer scratch org on 2026-11-26.
The saved tests run as a Minimum Access user granted read permissions. The
fixture asserts the user's visibility of the private parents and children
before measuring either operation. The class API is set for each org.tsv row.

Both probes were independently recaptured in a fresh Developer scratch org
at APIs 50.0 through 68.0. The direct pagination control at class APIs 62.0
through 68.0 also selects a child relationship without an explicit SOQL
access-level clause.
Anonymous Apex at APIs 62.0 through 68.0 measured direct and bind-map
pagination on the same child projection. It also measured precedence for
explicit USER_MODE and SYSTEM_MODE arguments to Database.query.

[Captured rows](../../../internal/apextest/testdata/conformance/r4g2_child_query/org.tsv)

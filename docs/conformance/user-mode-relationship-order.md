# USER_MODE relationship ORDER BY

The native grid archived on 2026-11-27 in commit
`5c5dde830e4d1d12ff5f9bb42af1484f826b1e01` identifies
`V35IaShapesTest.rel_order` in
`grid-retriage-int6/oracle-root/manifest-chunk-02.jsonl:161`.
Its Apex class is byte-identical to the class in this fixture.

Rows 314–325 of the fixture’s [org.tsv](../../internal/apextest/testdata/conformance/user_mode_inaccessible_shapes/org.tsv) contain the static and dynamic observations decoded
from the native capture assertions in `grid-retriage-int6/chunks/chunk-02.jsonl`,
lines 2720–2731 of that commit, one per API from 50.0 through 61.0.
The assertion carries the QueryException type, message and inaccessible-fields
map for each query. The grid records 50.0 through 61.0 as its difference range.

The original fixture contains the same observation at 62.0, 67.0 and 68.0
in rows 31, 135 and 239.

Rows 326–329 were captured on 2026-12-02 UTC in a fresh Developer scratch
org. A copy of the fixture helpers, test setup and `rel_order` method was
deployed for each source API from 63.0 through 66.0. Each copy used a
version-suffixed class name and matching ApexClass API version. The object,
field and permission-set metadata came from the fixture project.
`sf apex run test --synchronous` ran the selected method from each class.
All four assertions returned the same static and dynamic observations.

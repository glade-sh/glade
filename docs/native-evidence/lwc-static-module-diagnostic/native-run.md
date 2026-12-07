# LWC static module diagnostic

The retained rows in `internal/lwc/compile/testdata/oracle/lwc-static-module-diagnostic/org.tsv` record the static-only bundle at APIs 58, 65, 66 and 68. Native metadata deployment rejected the captured module at 58 and 65 and accepted it at 66 and 68, with differing local rejection text. Source and scratch cleanup were verified, according to the fixture README. Other APIs were not measured by these rows.

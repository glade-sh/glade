# Saved-test prefix increment on a final Long list

The archived Salesforce method outcomes in `internal/apextest/testdata/conformance/g3fix_ledger/final_long_prefix/org.tsv` cover API 50.0 through 68.0. Each row preserves the complete method result and gives the source revision, chunk and line. The fixture is case C166PF_054. Its saved-test wrapper is listed at line 46 of `grid-retriage-int6/oracle-root/manifest-chunk-09.jsonl` in the same revision.

In each run, consuming `++a[0]` from a final `List<Long>` ended the method before its terminal assertion. The method failed with a null exception type. The incident number varied by execution. Both copies of the diagnostic code were `-224041831` throughout the grid.

The selected ternary in C166PF_069 also faulted at every API in the same archive (chunk 05, lines 626–644). The saved-test controls in `final_collection_increment_expression.json` (C166PF_070) and `final_collection_increment_boundaries.json` (C166PF_105) record successful evaluation of the unselected ternary and the standalone prefix increment at APIs 62.0, 67.0 and 68.0. The anonymous route in `final_collection_increment_result_form.json` records HTTP 500 without an Apex method outcome.

The fold27 base reported the terminal assertion at all 19 versions. The corrected replay in `final_long_prefix/glade.tsv` retained the failed method, null exception type and both copies of the diagnostic code at every version. The per-execution incident number is the only literal difference from the archived Salesforce method result.

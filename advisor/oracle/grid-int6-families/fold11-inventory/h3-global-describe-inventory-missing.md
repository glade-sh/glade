# h3-global-describe-inventory-missing

Compared **57** exact keys, fixed **0**, and left **57** open. Both runs returned 57 raw differences. The candidate records the investigation with the pinned runtime source.

## Replay

Baseline `3c74e07a3c6989cfce82093fc70da502ece953a5`. Each key maps to one native outcome in chunk-06, chunk-11. The [exact-key ledger](h3-global-describe-inventory-missing.tsv) records that binding for every row. The input projection SHA-256 was `e8fa0c4279146f2800584714e9f70beb41ddf1b1e382a284078ab45226f05c04`.

Both overlay builds used `grid-retriage-int6/tools/build-oracle-glade.py` and produced identical executable digests. Each fast replay used its original chunk manifest, one exact API, and a group IDs file. The archived comparison rows carry native outcomes without their original capture bindings. The replay checked the exact archive keys, manifest shape, and Glade input fingerprints before applying `oracle-diff.py`'s comparison and report functions directly. Both executions returned identical Glade outcomes.

## Rule evidence

The edition, named membership checks, and ordered Event and Task arrays agreed. Both instance strings passed nonempty validation. The count remained literal pending a complete inventory on each side. A separate Glade capture validated unique keys, count equality, sample membership and the original observation for each cell.

The archived WhatId capture records a count and eight named checks. At APIs 62.0 and 67.0, the standalone plain controls corroborate the counts of 1,397 and 1,531. The plain control set contained 49 and 75 additional names at those APIs, respectively, with no Glade-only names in the six comparisons. Those full native lists come from separate fixture and route cells. The exact Salesforce captures still need full name inventories and evidence for membership differences.

The cloud checkout had no Salesforce CLI or configured scratch-org access for a fresh native capture.

[Rule and capture requirements](../h3-normalization.md) · [Classification](../h3-harness-classified.tsv) · [Native control](../../../../internal/apextest/testdata/conformance/whatid_targets_tiebreak/org.tsv) · [Supplemental evidence](../../../../internal/apextest/testdata/conformance/plain_global_describe/)

## Verification

The focused `go test -p 1 -count=1 -v ./internal/apextest` selection passed on the candidate runtime source.

- `TestPlainGlobalDescribeNativeConformance`
- `TestPlainGlobalDescribeUncapturedShapesKeepCatalog`

The private replay directory is `/tmp/grid-f11-inventory-evidence/h3-global-describe-inventory-missing`. It contains the native observations, separate baseline and candidate results and raw comparisons, the named-rule assessments, and the focused test results. The Glade-only inventory is in candidate-independent-inventory.jsonl.

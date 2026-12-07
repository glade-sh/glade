# h3-isp-inventory-payload-missing

Compared **38** exact keys, fixed **0**, and left **38** open. Both runs returned 38 raw differences. The candidate records the investigation with the pinned runtime source.

## Replay

Baseline `3c74e07a3c6989cfce82093fc70da502ece953a5`. Each key maps to one native outcome in chunk-10, chunk-11. The [exact-key ledger](h3-isp-inventory-payload-missing.tsv) records that binding for every row. The input projection SHA-256 was `a5ba6f6b5061384441d9b3a26d019f84bd8fc1ae30523cf7e9b659bbbbd02b4b`.

Both overlay builds used `grid-retriage-int6/tools/build-oracle-glade.py` and produced identical executable digests. Each fast replay used its original chunk manifest, one exact API, and a group IDs file. The archived comparison rows carry native outcomes without their original capture bindings. The replay checked the exact archive keys, manifest shape, and Glade input fingerprints before applying `oracle-diff.py`'s comparison and report functions directly. Both executions returned identical Glade outcomes.

## Rule evidence

Each capture_matrix outcome retained its ISP_END carrier and digest. Both sides reported 149 payload rows. The source API in each carrier is 62.0 or 67.0 according to the fixture. The replay API follows the manifest key. A separate Glade run captured every payload row and verified its same-execution digest using the original fixture source.

The supplemental TSV provides 145 query records per API and route. It covers query results of 88, 50, and one rows but lacks the full payload and digest linkage to the exact native execution. Those executions need full permission, assignment, and permission-set payloads for stable-identity comparison.

The cloud checkout had no Salesforce CLI or configured scratch-org access for a fresh native capture.

[Rule and capture requirements](../h3-normalization.md) · [Classification](../h3-harness-classified.tsv) · [Native control](../../../../internal/apextest/testdata/conformance/permission_set_inventory/org.tsv) · [Supplemental evidence](../../../../internal/apextest/testdata/conformance/permission_set_inventory/source/)

## Verification

The focused `go test -p 1 -count=1 -v ./internal/apextest` selection passed on the candidate runtime source.

- `TestPermissionSetInventoryNativeCounts`
- `TestPermissionSetInventoryNativeRows`
- `TestPermissionSetInventoryNativeSOQLRoutes`
- `TestGridH3SavedPermissionInventoryNativeConformance`

The private replay directory is `/tmp/grid-f11-inventory-evidence/h3-isp-inventory-payload-missing`. It contains the native observations, separate baseline and candidate results and raw comparisons, the named-rule assessments, and the focused test results. The Glade-only inventory is in candidate-independent-inventory.jsonl.

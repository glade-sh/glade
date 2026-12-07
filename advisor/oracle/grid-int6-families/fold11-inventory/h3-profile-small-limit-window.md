# h3-profile-small-limit-window

Compared **37** exact keys, fixed **0**, and left **37** open. Both runs returned 37 raw differences. The candidate records the investigation with the pinned runtime source.

## Replay

Baseline `3c74e07a3c6989cfce82093fc70da502ece953a5`. Each key maps to one native outcome in chunk-10, chunk-11. The [exact-key ledger](h3-profile-small-limit-window.tsv) records that binding for every row. The input projection SHA-256 was `ec0f7ee1bd68bbb988fb04742caea8b4d13d40ba0208677c88c9bb160ebb87dd`.

Both overlay builds used `grid-retriage-int6/tools/build-oracle-glade.py` and produced identical executable digests. Each fast replay used its original chunk manifest, one exact API, and a group IDs file. The archived comparison rows carry native outcomes without their original capture bindings. The replay checked the exact archive keys, manifest shape, and Glade input fingerprints before applying `oracle-diff.py`'s comparison and report functions directly. Both executions returned identical Glade outcomes.

## Rule evidence

The literal payloads differ in the small ascending windows, offset, nonnull query, and related-license window. The unbounded projection, LIMIT 5 and descending controls agreed.

The archived window controls repeat the same inventory. Carried controls show that a minimum-ID rule for LIMIT 1 would fail in Communities. The exact window probes still need full observations across independently varied Profile inventories, including imports or renames, to establish a product rule.

The cloud checkout had no Salesforce CLI or configured scratch-org access for a fresh native capture.

[Rule and capture requirements](../h3-normalization.md) · [Classification](../h3-harness-classified.tsv) · [Native control](../../../../internal/apextest/testdata/conformance/profile_order_limit/org.tsv) · [Supplemental evidence](../../../../internal/apextest/testdata/conformance/carried_conflict_isolation/org.tsv)

## Verification

The focused `go test -p 1 -count=1 -v ./internal/apextest` selection passed on the candidate runtime source.

- `TestProfileInventoryShapeNative`
- `TestStandardProfileInventoryNativeConformance`
- `TestProfileEveryLimitCellHasVariableNativeObservation`

The private replay directory is `/tmp/grid-f11-inventory-evidence/h3-profile-small-limit-window`. It contains the native observations, separate baseline and candidate results and raw comparisons, the named-rule assessments, and the focused test results.

# h3-profile-license-limit-winner

Compared **55** exact keys, fixed **0**, and left **55** open. Both runs returned 55 raw differences. The candidate records the investigation with the pinned runtime source.

## Replay

Baseline `3c74e07a3c6989cfce82093fc70da502ece953a5`. Each key maps to one native outcome in chunk-01, chunk-05, chunk-10. The [exact-key ledger](h3-profile-license-limit-winner.tsv) records that binding for every row. The input projection SHA-256 was `5de82a934b91e8c82818dc778d7680a2a3c387bda2ad0bccdcd0a9e428d06bf5`.

Both overlay builds used `grid-retriage-int6/tools/build-oracle-glade.py` and produced identical executable digests. Each fast replay used its original chunk manifest, one exact API, and a group IDs file. The archived comparison rows carry native outcomes without their original capture bindings. The replay checked the exact archive keys, manifest shape, and Glade input fingerprints before applying `oracle-diff.py`'s comparison and report functions directly. Both executions returned identical Glade outcomes.

## Rule evidence

The complete Profile Name and UserLicense.Name pair differed in the saved bridge and in standardWithout and adminWith. The archived Salesforce cells selected System Administrator and Salesforce. No alternate pair was admitted.

Byte-matching carried sources corroborate both named methods at APIs 62.0 and 67.0. The simpler ordered LIMIT recaptures show variability in their own route cells. The saved bridge uses a separate wrapper and method. These observations supply no rule for changing the shared Profile seed or query ordering for the exact grid cells.

The cloud checkout had no Salesforce CLI or configured scratch-org access for a fresh native capture.

[Rule and capture requirements](../h3-normalization.md) · [Classification](../h3-harness-classified.tsv) · [Native control](../../../../internal/apextest/testdata/conformance/carried_conflict_isolation/org.tsv) · [Supplemental evidence](../../../../docs/native-captures/profile_limit_recheck/native-run.md)

## Verification

The focused `go test -p 1 -count=1 -v ./internal/apextest` selection passed on the candidate runtime source.

- `TestProfileInventoryShapeNative`
- `TestStandardProfileInventoryNativeConformance`
- `TestProfileEveryLimitCellHasVariableNativeObservation`
- `TestVariableProfileObservationMembership`
- `TestProfileVariableCellsRequireContradictoryCapture`

The private replay directory is `/tmp/grid-f11-inventory-evidence/h3-profile-license-limit-winner`. It contains the native observations, separate baseline and candidate results and raw comparisons, the named-rule assessments, and the focused test results.

# d1-dispatch

Compared 39 exact keys. Fixed 0. Still open 39. Already equal on the baseline 0.

The baseline was built at `3c74e07a3c6989cfce82093fc70da502ece953a5`. Both runs used the checkout’s debug overlay, per-chunk manifests and exact API selections. The comparisons use `oracle-diff.py` on the observed native and replay outcomes, as in `replay_chunk.py`. The date sweep used the supplied retained manifest. The row-key TSV SHA-256 is `863b8e981874a76f419c09877489e01fdc90330c5edc38c3e0c95165763624ba`.

The [observations](observations.jsonl) group identical outcomes from the same probe and chunk and list every API version in each group. Each row includes the native, baseline and candidate payloads.

## Findings

- In the retained date sweep, a saved test calling Date.valueOf(Datetime) keeps the UTC hour and truncates the minutes through API 53. It returns midnight from API 54. The earlier local sweep expectation for APIs 50–52 preceded the native observations.
- The three app/module describe calls throw System.SecurityException in the native test. The global describe continues to reflect available objects. The independent native matrix under `internal/apextest/testdata/conformance/org_object_availability_routes` also observes the security boundary at 62 and 67 across three org configurations.
- The clock fixture counts changes between consecutive millisecond samples in two loops. Independent executions of the same probe at API 62 recorded (4, 1) and (0, 0) changes, and at API 67 recorded (0, 2) and (2, 2). The independent observations are under `internal/apextest/testdata/conformance/native_behavior_matrix/org.tsv`.

## Regression coverage

The pre-fix date regression returned midnight at 50–52. The pre-fix schema regression allowed all three calls at APIs 50, 62, 67 and 68. The candidate keeps the previous describe-map behavior available to local hosts through an explicit opt-in. The named-test overlay delivers raw VM debug messages, while native USER_DEBUG text escapes literal pipes as `&#124;`. The exact comparison retains this distinction.

All 39 keys remain open under strict comparison. On the 19 schema keys and three retained date keys, the candidate matches every payload character apart from the debug transport’s pipe encoding. The other 17 keys also differ in the CLOCK_TICKS line. The saved JSONL contains both original representations.

The Apex gate window sweep passed at APIs 50 through 54. The describe-map projection matrix exceeded the ten-minute Go test deadline in a combined run. All 14 groups passed on retry, covering each of seven org configurations on both loading routes.

## Focused candidate checks

- `internal/apextest` passed `TestDateValueOfDatetimeAPI5354NativeConformance`, `TestDescribeMapWriteIsolationProjectRoutes`, `TestDescribeMapWriteIsolationProjectRoutesNamespaced62`, `TestDescribeMapWriteIsolationProjectRoutes67`, `TestDescribeMapWriteIsolationProjectRoutesNamespaced67`.
- `internal/vm` passed `TestSchemaStaticAppAndModuleDescribe`, `TestExecDescribeTabsFromLocalMetadata`, `TestDateValueOfLegacyHour`, `TestDescribeMapKeySetWritesKeepPrivateHolders`, `TestGlobalDescribeWriterDetachesOnlyItself`, `TestNamespacedGlobalDescribeNativeUnitLookupRoutes`, `TestOrgObjectAvailabilityDescribeAliases`, `TestSchemaAppModuleDescribeSecurity`, `TestTypeTextGlobalDescribePreservesBaseCountsAndOtherDescribeMaps`, `TestNamesOnlyGlobalDescribeMatchesCompletedSpread`.

## Replay binaries

- Baseline SHA-256 `c0151a229f9c1df71b79e4aa24f23a0b8a23def7641e39e0628b791022ff0c03`
- Candidate SHA-256 `613b93fb77326c9d1e538351e5698d642aee12624fba00ba2fecf0405ec87f4f`

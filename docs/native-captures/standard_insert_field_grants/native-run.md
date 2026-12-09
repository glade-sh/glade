# Default insert field grants

The API 67.0 assignment controls were captured on 2026-12-02 using the owned projects named in `internal/apextest/testdata/conformance/standard_insert_field_grants/assignment_controls.tsv`. Activity, NumberText, and Linden ran on a Developer scratch org. PersonAlias ran on a separate Developer scratch org created with the fixture's PersonAccounts definition.

For each project, deploy its objects and permission set at API 67.0. Confirm that the running administrator has no assignment to that set. Set the project source API and each Apex class API to 67.0. Validate the full `force-app` directory with `sf project deploy start --dry-run --test-level RunSpecifiedTests`, specifying the named test class with `--tests`. Record the selected method's exception type and entire message from the deployment's test results. Assign the listed permission set with `sf org assign permset` and repeat the same validation. Remove that assignment after capture and query PermissionSetAssignment to verify removal.

For every fixture, the unassigned result reproduces the field access exception in the earlier API 67.0 and 68.0 observations in `org.tsv`. With its set assigned, the selected method returns the same observation payload as the earlier positive API 67.0 fixture rows. Those earlier positive rows omit the identity of the grant source. The new controls record the assignment directly.

The temporal query fixture has a separate record of its original assignment. The capture inventory in `internal/apextest/captured_fixture_org_test.go` lists `query_temporal_routes`, whose project defines `TemporalQueryAccess`.

The Dev Hubs confirmed deletion of both scratch orgs used for these controls.

## Source APIs 50.0 through 66.0

The lower-version controls in `early_version_controls.tsv` cover eight saved test methods at each of the 17 source APIs. Each method returned the same exception type and message throughout that range.

Five entries came from the native capture ledgers below. Line numbers follow source API order from 50.0 through 66.0. Duplicate native observations agreed.

| Entry | Git object and file | Native lines |
| --- | --- | --- |
| `NumberTextProbeTest.observeNumber` | `ea672133b9e83c7ff08af582d1b806ba1c3bec69:ledger/native-c0-import-6a702f4bd38b-0003.jsonl` | 53, 55, 56, 58, 60, 62, 64, 65, 67, 69, 71, 72, 74, 75, 76, 77, 78 |
| `PersonAliasProbeTest.observeAlias` | `9e342924ca830087ae21eda4a150f084fa8c90d1:ledger/native-s16-17-18-19of20.external-78f9e47dc6.part-000001.jsonl` | 1147, 1149, 1153, 1155, 1156, 1158, 1163, 1166, 1172, 1177, 1181, 1184, 1187, 1190, 1194, 1197, 1200 |
| `VersionProbe35288385a3ef.probe` | `ea672133b9e83c7ff08af582d1b806ba1c3bec69:ledger/native-c0-import-6a702f4bd38b-0003.jsonl` | 5, 7, 12, 16, 20, 25, 29, 31, 32, 33, 35, 37, 39, 40, 43, 44, 46 |
| `VersionProbe571ae27a4df1.probe` | `9e342924ca830087ae21eda4a150f084fa8c90d1:ledger/native-s16-17-18-19of20.external-a9b96a8191.jsonl` | 3, 4, 7, 20, 24, 38, 53, 69, 77, 108, 124, 146, 164, 195, 200, 225, 251 |
| `VersionProbe8866f8f01adb.probe` | `9e342924ca830087ae21eda4a150f084fa8c90d1:ledger/native-s16-17-18-19of20.external-78f9e47dc6.part-000001.jsonl` | 1073, 1076, 1079, 1084, 1086, 1087, 1090, 1095, 1098, 1101, 1107, 1110, 1116, 1121, 1128, 1132, 1135 |

The remaining three methods ran on 2026-12-02 in a fresh Developer scratch org with no assignments to the two fixture permission sets. Each validation used the Activity and Linden fixture metadata. The Activity wrapper enclosed the fixture's anonymous input in its saved test method. The project and all five Apex classes used the source API under test. The Linden flows retained their declared API. Metadata API 68.0 carried every validation.

At each version, the capture ran `sf project deploy start --dry-run --api-version 68.0 --source-dir force-app --test-level RunSpecifiedTests --tests ActivityFieldProbeTest --tests VersionProbe238ef846fe85 --tests LindenProbeTest --wait 10 --json`. All components validated. The three selected test methods returned intentional assertion failures. The capture recorded the full exception type and message for `observeFields`, `probe` and `t3`, including Linden's multiline payload. All 136 lower-version outcomes matched the corresponding Glade CLI results.

The Dev Hub reported one active scratch org for this signup before capture and zero after deletion.

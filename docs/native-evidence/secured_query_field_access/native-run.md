# Saved Apex secured query captures

The archived Salesforce observations in `org.tsv` come from `grid-retriage-int6/chunks/` at commit `5c5dde830e4d1d12ff5f9bb42af1484f826b1e01` (November 27, 2026). The source column identifies the original file and line. Each row retains the selected method, status, exception type, and assertion message. Environment-specific record IDs in the four JSON slots `orgId`, `profileId`, `userId`, and `Id` use the archive's `<id>` placeholder. Query messages and inaccessible-field collections are preserved in full.

| Saved Apex method | Repository fixture | Archived probe |
| --- | --- | --- |
| DootSoqlQ4TestB1031.semi | soql_security_q4_c14 | methodfixture-cb38eb658ac2ccae5c51d068 |
| DootSoqlQ4TestB1031.anti | soql_security_q4_c14 | methodfixture-f3d3cf08afef107b620ba4c9 |
| AdminProbe.adminDirect | admin_optional_field_api_matrix | remaining-2e0617fe77818becda87c7e1 |
| C11Q14R62C1.hiddenGroup | c11_q14_corrected | remaining-d52a40e17c454d1d0278b3f2 |
| DootSoqlQ4TestB1031.allowed | soql_security_q4_c14 | methodfixture-82696ce2fdbe465ba559a5ae |
| C11Q14R62C1.allowedGroup | c11_q14_corrected | remaining-461fad850149270a0645b518 |
| C11Q14R62C1.systemGroup | c11_q14_corrected | remaining-2cadda73a57b784185dfce52 |
| C11Q4R62C1.semi | c11_q345 | remaining-7f2d7ff1909c772f8b4177e4 |
| C11Q4R62C1.anti | c11_q345 | remaining-e88c457f938edfaaa16cd2a2 |

The archived compact semi-join and anti-join entries cover APIs 50–61. Their fixture also contains native rows at 62 and 67. For APIs 62–68, the restricted C11 fixture runs the same query on the same object and field grants and captures the complete exception inside its own assertion envelope. Each replay uses the corresponding repository project and stamps only the project and class metadata with the row's source API. The Apex source, including its fixed capture labels, stays byte-for-byte identical.

## Direct compact fixture capture at APIs 62–68

On December 2, 2026 at 05:03:31 UTC, Salesforce ran all 21 combinations of `semi`, `anti`, and `allowed` with class APIs 62.0 through 68.0 in one fresh Developer scratch org. The deployment used the objects and permission set from `soql_security_q4_c14/project`. Seven copies of the owned Apex class carried distinct class-name suffixes and class metadata versions. The method bodies and setup assertions were identical. The deployment succeeded.

The 14 denial rows marked with the capture timestamp in `org.tsv` are the direct method observations. All seven allowed controls matched the archived observations after record ID normalization. The scratch org was deleted and its absence from the Dev Hub's active scratch orgs was verified.

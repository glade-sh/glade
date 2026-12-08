# User-mode DML statement exceptions inside System.runAs

Each column in `org.tsv` is the text after `Assertion Failed: RESULT => ` from the named Apex test method. Each row identifies the source API of the class executing the DML. The actor has read access to the custom object and owns the delete target. The insert uses a singleton Account with no Name.

## Archived Salesforce observations

At revision `5c5dde830e4d1d12ff5f9bb42af1484f826b1e01` of the campaign repository, the following files under `grid-retriage-int6/chunks/` record the native test messages.

| Probe | Source APIs | File and lines |
| --- | --- | --- |
| SamProbe62.d1_03_del_user | 50–58 | chunk-07.jsonl 2890–2898 |
| SamProbe66.d1_03_del_user | 50–58 | chunk-10.jsonl 3132–3140 |
| SamProbe67.d1_03_del_user | 50–58 | chunk-06.jsonl 2885–2893 |
| SamProbe68.d1_03_del_user | 50–58 | chunk-05.jsonl 2953–2961 |
| SamGate55.d5_05_account_no_name | 50–54 | chunk-01.jsonl 2897–2901 |

The existing `sharing_access_modes/org.tsv` lines 4, 151, 298 and 445 supply the delete results at 62, 66, 67 and 68. The insert results at 55–62 and 67 come from `sharing_access_gate/org.tsv` lines 7, 20, 33, 46, 59, 72, 85, 98 and 111. Commit `04e90085ca0606c54daba7754df315e054dadb8b` also records the API 54 result for the equivalent SamNeighbor54 missing-Name statement.

The all-or-none Database.delete control, d1_07b_dbdel_t, reaches the same grant check. The archived chunk-04.jsonl lines 3192 and 3193 record SecurityException at API 57 and TypeException at API 58.

## Supplemental capture on 2026-12-02 UTC

A fresh Developer scratch org supplied the remaining eleven cells. The deployment used the objects, permission sets and SamFmt class from `sharing_access_modes/project`. For delete, the class retained the original SamProbe62 user setup, ro, fin and d1_03_del_user methods. For insert, the class used the single-method SamGate50 from `sharing_access_gate/project`. Class names were made unique and each class metadata file specified its row's source API.

| Method | Source APIs |
| --- | --- |
| d1_03_del_user | 59, 60, 61, 63, 64, 65 |
| d5_05_account_no_name | 63, 64, 65, 66, 68 |

Deployment used `sf project deploy start --source-dir force-app --api-version 68.0`. Each `sf apex run test --class-names <class> --synchronous --result-format json --api-version 68.0` returned one named test assertion. After capture, the scratch org was deleted and its Dev Hub ScratchOrgInfo status was verified as Deleted.

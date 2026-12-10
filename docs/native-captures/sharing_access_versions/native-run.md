# Versioned sharing and access mode observations

The saved Apex tests and metadata come from the three sharing_access fixture projects under `internal/apextest/testdata/conformance`. The versioned observations and case table are in `sharing_access_versions` in that directory. The grid uses the selected source API for the test class and its companions. The assertions return the result of the operation, including the stored field or row count where applicable.

The table below identifies the archived native rows in commit `archived-campaign-capture` (2026-11-27). Paths are relative to `archived-grid/chunks`. The manifest in `archived-grid/oracle-root/manifest-chunk-NN.jsonl` associates each probe with its entry point. Every cited result has status `fail` and exception type `System.AssertException`.

| Entry point | API versions | Native rows |
| --- | --- | --- |
| SamExtra62.u3_06_undelete_user | 50.0–61.0 | chunk-02.jsonl:3201–3212 |
| SamExtra66.u3_06_undelete_user | 50.0–61.0 | chunk-08.jsonl:3123–3134 |
| SamExtra67.u3_06_undelete_user | 50.0–61.0 | chunk-05.jsonl:2764–2775 |
| SamExtra68.u3_06_undelete_user | 50.0–61.0 | chunk-07.jsonl:2759–2770 |
| SamFollow62.f_adm_nopsa_ins_user | 50.0–68.0 | chunk-01.jsonl:2927–2945 |
| SamFollow62.f_adm_psa_cond_ins_user | 50.0–68.0 | chunk-04.jsonl:2676–2694 |
| SamFollow62.f_adm_psa_uncond_ins_user | 50.0–68.0 | chunk-09.jsonl:2976–2994 |
| SamFollow62.f_undelete_obj_user | 50.0–61.0 | chunk-05.jsonl:3369–3380 |
| SamFollow66.f_adm_nopsa_ins_user | 50.0–68.0 | chunk-06.jsonl:3226–3244 |
| SamFollow66.f_adm_psa_cond_ins_user | 50.0–68.0 | chunk-03.jsonl:3359–3377 |
| SamFollow66.f_adm_psa_uncond_ins_user | 50.0–68.0 | chunk-10.jsonl:2529–2547 |
| SamFollow66.f_undelete_obj_user | 50.0–61.0 | chunk-03.jsonl:3412–3423 |
| SamFollow67.f_adm_nopsa_ins_user | 50.0–68.0 | chunk-09.jsonl:2934–2952 |
| SamFollow67.f_adm_psa_cond_ins_user | 50.0–68.0 | chunk-11.jsonl:2597–2615 |
| SamFollow67.f_adm_psa_uncond_ins_user | 50.0–68.0 | chunk-01.jsonl:3016–3034 |
| SamFollow67.f_undelete_obj_user | 50.0–61.0 | chunk-03.jsonl:3048–3059 |
| SamFollow68.f_adm_nopsa_ins_user | 50.0–68.0 | chunk-00.jsonl:2906–2924 |
| SamFollow68.f_adm_psa_cond_ins_user | 50.0–68.0 | chunk-11.jsonl:2555–2573 |
| SamFollow68.f_adm_psa_uncond_ins_user | 50.0–68.0 | chunk-08.jsonl:2724–2742 |
| SamFollow68.f_undelete_obj_user | 50.0–61.0 | chunk-01.jsonl:2946–2957 |
| SamProbe62.d2_del_W_dbsf | 50.0–58.0 | chunk-10.jsonl:2925–2933 |
| SamProbe62.d2_upd_W_dbdf | 50.0–58.0 | chunk-07.jsonl:3184–3192 |
| SamProbe62.d2_upd_W_dbsf | 50.0–58.0 | chunk-04.jsonl:3322–3330 |
| SamProbe66.d2_del_W_dbsf | 50.0–58.0 | chunk-11.jsonl:2649–2657 |
| SamProbe66.d2_upd_W_dbdf | 50.0–58.0 | chunk-10.jsonl:3243–3251 |
| SamProbe66.d2_upd_W_dbsf | 50.0–58.0 | chunk-02.jsonl:3314–3322 |
| SamProbe67.d2_del_W_dbsf | 50.0–58.0 | chunk-10.jsonl:3304–3312 |
| SamProbe67.d2_upd_W_dbdf | 50.0–58.0 | chunk-09.jsonl:2925–2933 |
| SamProbe67.d2_upd_W_dbsf | 50.0–58.0 | chunk-02.jsonl:2648–2656 |
| SamProbe68.d2_del_W_dbsf | 50.0–58.0 | chunk-02.jsonl:2585–2593 |
| SamProbe68.d2_upd_W_dbdf | 50.0–58.0 | chunk-00.jsonl:2991–2999 |
| SamProbe68.d2_upd_W_dbsf | 50.0–58.0 | chunk-05.jsonl:2878–2886 |

The original family org.tsv files supply the fixture observations at 62.0, 66.0, 67.0, and 68.0. The sharing_access_extra table also includes four earlier undelete captures. The version table groups identical complete assertion messages. Its captured_apis column includes only versions with a direct observation.

## Supplemental Salesforce capture

On 2026-12-02 UTC, a fresh Developer scratch org ran the missing 24 method/version combinations synchronously with Salesforce CLI 2.159.7. The deployment used the objects and permission sets from sharing_access_modes. For each source API, the deployed test classes used the setup and selected test method bodies from the corresponding API 62 fixture class. The class names, SamShW and SamFmt references, and class metadata were versioned together. The sibling fixture copies use the same method bodies after substituting their version suffixes.

| Source APIs | Fixture class | Methods | Observations |
| --- | --- | --- | ---: |
| 59, 60, 61, 63, 64, 65 | SamProbe62 | d2_upd_W_dbdf, d2_upd_W_dbsf, d2_del_W_dbsf | 18 |
| 63, 64, 65 | SamExtra62 | u3_06_undelete_user | 3 |
| 63, 64, 65 | SamFollow62 | f_undelete_obj_user | 3 |

All 24 tests returned their deliberate System.AssertException. Each complete message matched the corresponding observation in org.tsv. The Dev Hub recorded the scratch org as Deleted with a deletion timestamp and zero matching ActiveScratchOrg rows.

## Two-pass capture at APIs 50.0–68.0

On 2026-12-02 UTC, one fresh Developer scratch org ran all 32 saved-test entry points in `cases.tsv` twice at each of the 19 source APIs. The two passes each produced 608 observations. Salesforce CLI 2.159.7 deployed the fixture objects and permission sets from `sharing_access_modes`. For each version, the deployment included the setup and selected methods from each of the 12 named fixture classes, the four with-sharing companions’ update and delete methods, and the fixture formatter. A source API suffix on class names and references allowed the versions to coexist. A Tooling API query confirmed the requested `ApexClass.ApiVersion` for all 323 deployed classes.

Each pass submitted five separate Apex test jobs with parallel Apex testing disabled. The repeat used fresh job IDs and ran the same saved methods in new test transactions. The table gives the UTC result collection times.

| Source APIs | Observations per pass | First pass | Repeat |
| --- | ---: | --- | --- |
| 50.0–53.0 | 128 | 08:32:34 | 08:41:16 |
| 54.0–57.0 | 128 | 08:34:19 | 08:44:11 |
| 58.0–61.0 | 128 | 08:36:23 | 08:45:58 |
| 62.0–65.0 | 128 | 08:38:04 | 08:49:18 |
| 66.0–68.0 | 96 | 08:39:23 | 08:50:37 |

Every method returned its deliberate `System.AssertException`. The complete messages, including the stored names, row counts and field access controls, matched the archived expectations. Both undelete probes returned `System.SecurityException` through 57.0 and `System.DmlException` from 58.0 through 68.0.

In `org.tsv`, rows 2–11 retain the archived expectations, rows 12–21 record the first pass, and rows 22–31 record the repeat. Within each fresh pass a row groups identical complete messages for all four classes named for the method in `cases.tsv` at every listed API. The Dev Hub confirmed the capture org had status `Deleted`, a deletion timestamp and zero matching `ActiveScratchOrg` records.

## Local fixture replay

The test ran 32 entry points at each of the 19 source APIs. With the runtime
from `481bd978734143cf23a5b74ae4d25d65e2d151eb`, 184 of 608 observations
differed from the native rows. The replay includes all 129 pairs in the gate
report. It also covers sibling classes and undelete at APIs 51–56.

| Operation | APIs with differences | Failing observations |
| --- | --- | ---: |
| Partial update, default and explicit system mode | 50–58 | 72 |
| Partial delete, explicit system mode | 50–58 | 36 |
| Administrator field describe after user-mode insert | 59 | 12 |
| User-mode undelete by ID | 51–56, 59–60 | 64 |

With the fixes applied, all 608 observations matched the captured exception
type, status, and complete message.

## Administrator field permissions with a deployed, unassigned grant

On 2026-12-04 UTC two nonnamespaced Developer scratch orgs each ran the sharing
and replay-describe fixtures together. Both deployed the sharing objects and
permission sets, the replay fixture's API 59 record and event definitions, and
its permission set. Neither org assigned a permission set. The control org also
deployed the Admin profile field grant in
`sharing_access_versions/unassigned_field_describe/Admin.profile-meta.xml`.
This was the only change to the request metadata.

Each org ran the saved methods twice at source APIs 58.0, 59.0, 60.0 and 67.0.
ApexClass.ApiVersion confirmed the versions of the test classes and their
companions. The first org ran from 13:00:12 to 13:02:57 UTC and the profile
control from 13:02:49 to 13:05:34 UTC. Each deletion returned success. The
verification for each org returned NamedOrgNotFoundError.

The case table and ledger are in
`internal/apextest/testdata/conformance/sharing_access_versions/unassigned_field_describe`.
Each ledger row combines five test results from the same fixture, pass and
source API. The original column retains the complete assertion from the saved
fixture. The remaining columns record the standalone describe, the first
describe after an insert, the describe read both before and after an insert
(including the retained result), and a subsequent fresh transaction. The insert
used Name and the optional text field. Each denial records its exception type,
status and field list. The fresh transaction ran in a separate test job.
Both passes are retained separately.

The four instrumented methods read the running administrator's profile and
queried ObjectPermissions and FieldPermissions through Parent.ProfileId, using
SObjectType and the qualified field name. They queried PermissionSetAssignment
by AssigneeId with IsActive true, including the group or set name and
IsOwnedByProfile. All four methods in each row observed the recorded context.
The only active assignment was the profile-owned set. Both objects had all six
recorded profile object permissions in both orgs.

At all four APIs, an absent profile field row produced false before DML, after
the caught denial, and in a fresh transaction. Adding read and edit permission
for the replay field made its standalone flags true and its insert succeed.
The sharing field remained inaccessible in that same org. The two passes
agreed in each configuration.

The original unassigned API 59 replay row (ordinary_controls/org.tsv, line 19)
records `111111100010|STRING`. The new default-profile observations record
`000111100010|STRING` for the same operation. All nine non-access flags and the
type agree. The profile-grant control reproduced the entire original result
without assigning the deployed set. The original capture omitted the profile's
field permissions, so the source of its effective access is unknown. The replay
retains the original three true flags in the measured positive control and
checks all three false flags for the measured default profile.

## Independent scratch org recapture

On 2026-12-02 UTC, a new Developer scratch org ran all 32 entry points in `cases.tsv` twice at each API from 50.0 through 68.0. Salesforce CLI 2.159.7 deployed the same fixture objects, permission sets, selected methods, setup, sharing companions and formatter described above. A Tooling API query verified the source API of all 323 deployed classes. Parallel Apex testing was disabled. Each pass used five distinct test jobs, with fresh transactions for the repeat.

| Source APIs | Observations per pass | First pass (UTC) | Repeat (UTC) |
| --- | ---: | --- | --- |
| 50.0–53.0 | 128 | 11:18:50 | 11:34:10 |
| 54.0–57.0 | 128 | 11:22:03 | 11:37:15 |
| 58.0–61.0 | 128 | 11:25:02 | 11:40:15 |
| 62.0–65.0 | 128 | 11:28:43 | 11:43:51 |
| 66.0–68.0 | 96 | 11:30:59 | 11:45:54 |

All 1,216 results were deliberate `System.AssertException` failures. After fixture ID masking, each complete message matched the archived result for that method and API across all four sibling classes. In `org.tsv`, rows 32–41 record the first pass and rows 42–51 record the repeat. Both passes reproduced the undelete exception type change at API 58.0. After deletion, the Dev Hub reported status `Deleted`, a deletion timestamp and zero matching `ActiveScratchOrg` records.

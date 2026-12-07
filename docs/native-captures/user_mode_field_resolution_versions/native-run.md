# USER_MODE field resolution by Apex source version

Each entry point ran as a saved Apex test. The archived grid at commit `5c5dde830e4d1d12ff5f9bb42af1484f826b1e01` associates each entry point with its probe in `grid-retriage-int6/oracle-root/manifest-chunk-NN.jsonl`. The table cites the Salesforce outcomes in `grid-retriage-int6/chunks`. All cited rows failed with the intended `System.AssertException` capture. The join probes retain their Apex API label literal when their class metadata version changes. The three execution identity fields are redacted.

| Entry point | Source APIs | Archive file and lines |
| --- | --- | --- |
| C11Q4R62C1.semi | 50.0–68.0 | chunk-04.jsonl:4247–4265 |
| C11Q4R67C1.anti | 50.0–68.0 | chunk-02.jsonl:3860–3878 |
| V35IaShapesTest.acct_rel | 50.0–61.0 | chunk-03.jsonl:3220–3231 |
| V35IaShapesTest.agg_group2 | 50.0–61.0 | chunk-10.jsonl:2953–2964 |
| V35IaShapesTest.g_group_in_having_both | 50.0–61.0 | chunk-08.jsonl:3295–3306 |
| V35IaShapesTest.g_group_only | 50.0–61.0 | chunk-07.jsonl:3064–3075 |
| V35IaShapesTest.g_group_two_in | 50.0–61.0 | chunk-08.jsonl:3372–3383 |
| V35IaShapesTest.m_denied_lookup_where | 50.0–61.0 | chunk-07.jsonl:2992–3003 |
| V35IaShapesTest.o_child_where_then_order | 50.0–61.0 | chunk-10.jsonl:3252–3263 |
| V35IaShapesTest.o_group_having | 50.0–61.0 | chunk-06.jsonl:3283–3294 |

The original `user_mode_inaccessible_shapes/org.tsv` also records both query arms at APIs 62.0, 67.0 and 68.0. The following lines are relative to that fixture.

| Method | 62.0 | 67.0 | 68.0 |
| --- | --- | --- | --- |
| acct_rel | 52 | 156 | 260 |
| agg_group2 | 41 | 145 | 249 |
| g_group_in_having_both | 93 | 197 | 301 |
| g_group_only | 90 | 194 | 298 |
| g_group_two_in | 95 | 199 | 303 |
| m_denied_lookup_where | 76 | 180 | 284 |
| o_child_where_then_order | 103 | 207 | 311 |
| o_group_having | 99 | 203 | 307 |

On 2026-12-02 at 03:46 UTC a Developer scratch org ran the eight shape probes at class APIs 63.0, 64.0, 65.0 and 66.0. A Metadata API 67.0 validation deployed the original fixture objects and permission set with four version-suffixed copies of the test class. Each copy retained the original setup, helpers, baseline and eight test methods. All four baselines passed. All 32 capture assertions returned the exact messages in the versioned `org.tsv` after removing the Metadata API exception-type prefix. A prior validation returned the same inventory. The Dev Hub confirmed removal of both scratch orgs.

## Independent repeats on one Developer scratch org

On 2026-12-02 UTC, two independent Metadata API 68.0 validations ran on one fresh Developer scratch org. Each validation deployed the fixture objects and permission sets with five saved test classes at each integer Apex source API from 50.0 through 68.0. Each class copy carried its own ApexClass API version and version-suffixed name. It retained the original setup, helper methods, arithmetic baseline and selected test bodies. The join classes kept their original API string literals.

| Run | UTC interval | Rows in the versioned org.tsv | Capture assertions | Passing baselines |
| --- | --- | --- | ---: | ---: |
| 1 | 07:02:09–07:04:49 | 12–334 | 228 | 95 |
| 2 | 07:04:49–07:08:26 | 335–657 | 228 | 95 |

Each run used a separate check-only deployment with `RunSpecifiedTests` selecting all 95 class copies. At every source version Salesforce returned eight shape assertions (each containing static and dynamic query results), two restricted join assertions, two admin join controls and five passing baselines. All classes compiled. Both runs matched for all 323 class-version-method combinations.

The table preserves the serialized assertion messages, including JSON field order, after removing the Metadata API exception-type prefix. Join actor, profile, organization and returned row IDs were validated as 18-character Salesforce IDs and redacted. The original ten archived assertions remain on lines 2–11. At 07:08:37 UTC the owning Dev Hub confirmed zero matching active scratch org records after deletion.

[Case sources](../../../internal/apextest/testdata/conformance/user_mode_field_resolution_versions/cases.tsv) · [Native observations](../../../internal/apextest/testdata/conformance/user_mode_field_resolution_versions/org.tsv)

# Saved DML in the SOQL rollover fixture

The native grid records a deployment rejection for every API from 50.0 through 68.0. Each of the 19 captures contains 20 occurrences of `Variable does not exist: SYSTEM_MODE` across five test classes. One error is in the selected class, `DootSoqlQ8TestB1031`, at line 19, column 264. Across the five classes each reported column is 21 characters after the start of an `insert as system` statement.

| Native evidence | Source |
| --- | --- |
| Nineteen version-specific deployment results in ascending API order | `5c5dde830e4d1d12ff5f9bb42af1484f826b1e01:grid-retriage-int6/chunks/chunk-05.jsonl:3143–3161` |
| Entry class, method, four companion classes, default scratch definition | `5c5dde830e4d1d12ff5f9bb42af1484f826b1e01:grid-retriage-int6/oracle-root/manifest-chunk-05.jsonl:198` |
| Successful native execution of the selected method from the identical class source at 62.0 and 67.0 | `internal/apextest/testdata/conformance/soql_controls_c14/org.tsv:9` and `:17` |
| Native execution of the identical companion class DootSoqlQ7TestB1031 at every API from 50.0 through 68.0 | `5c5dde830e4d1d12ff5f9bb42af1484f826b1e01:grid-retriage-int6/chunks/chunk-06.jsonl:3195–3213`, class blob `d991162bc0cc463c3019a7ad1dd3b664f3fdfc0f` |

## DEPLOY_FIXTURE_COMPANION

The C1 native capture deployed eight test units together. A separate unit in that batch declares a project enum named `AccessLevel` with the members `LOCAL` and `OTHER`. Its test executed and observed `AccessLevel.LOCAL` before Salesforce rejected the rollover fixture's `insert as system` statements at each API. The five-class rollover fixture contains neither the enum nor an explicit reference to it. Every class body in the isolated `soql_controls_c14/project` is byte-identical to the corresponding grid source. Its native rows at APIs 62 and 67 include the selected method's query result.

The immutable native ledger is commit `9e342924ca830087ae21eda4a150f084fa8c90d1`. All 38 observations below share one capture lease. The completion record at `ledger/leases-s16-17-18-19of20.jsonl:21` verifies return to baseline at 05:13:43 UTC, after the last failure. The timing row at `ledger/timing-s16-17-18-19of20.jsonl:25` identifies the eight-unit test batch. The enum source is `internal/apextest/testdata/conformance/source_enum_access_json_routes/project/force-app/main/default/classes/AccessLevel.cls:1`.

The contemporaneous fast runner deployed the classes with partial success, ran the passing units, and retried failed units in that same org. Its test-batch loop purged code after it finished the API versions. See commit `0ace57a14d081822a38804cc2c2f8bfcefc67c40` at `oracle_fastorg.py:128` and `oracle-fast.py:255,304,325,361`.

The receipt line numbers below refer to `ledger/native-s16-17-18-19of20.part-000001.jsonl` in the immutable native ledger. Times are UTC on November 25, 2026. Each rollover outcome exactly equals the corresponding grid capture, including all 20 native component diagnostics and their timestamps.

| API | Enum receipt line | Enum test observed | Rollover receipt line | Salesforce deploy error |
| --- | ---: | --- | ---: | --- |
| 50.0 | 6795 | 04:56:15.414 | 6841 | 04:56:22.000 |
| 51.0 | 6935 | 04:56:59.049 | 6944 | 04:57:04.000 |
| 52.0 | 7026 | 04:57:36.289 | 7035 | 04:57:43.000 |
| 53.0 | 7166 | 04:58:22.540 | 7175 | 04:58:31.000 |
| 54.0 | 7257 | 04:59:09.116 | 7278 | 04:59:16.000 |
| 55.0 | 7397 | 04:59:58.184 | 7420 | 05:00:04.000 |
| 56.0 | 7770 | 05:03:21.797 | 7794 | 05:03:29.000 |
| 57.0 | 7848 | 05:04:11.499 | 7857 | 05:04:19.000 |
| 58.0 | 7904 | 05:05:00.517 | 7913 | 05:05:07.000 |
| 59.0 | 7981 | 05:06:04.915 | 7992 | 05:06:12.000 |
| 60.0 | 8041 | 05:06:53.948 | 8052 | 05:07:00.000 |
| 61.0 | 8101 | 05:07:45.405 | 8112 | 05:07:51.000 |
| 62.0 | 8144 | 05:08:28.001 | 8168 | 05:08:35.000 |
| 63.0 | 8202 | 05:09:20.286 | 8226 | 05:09:27.000 |
| 64.0 | 8260 | 05:10:00.363 | 8269 | 05:10:09.000 |
| 65.0 | 8311 | 05:11:09.252 | 8322 | 05:11:15.000 |
| 66.0 | 8353 | 05:11:50.343 | 8366 | 05:11:55.000 |
| 67.0 | 8404 | 05:12:29.964 | 8414 | 05:12:36.000 |
| 68.0 | 8453 | 05:13:02.088 | 8466 | 05:13:07.000 |

Glade at `52f94eacf4a1f11157ae78ca13367deae4ae75e3` accepted the isolated five-class deployment at every API from 50.0 through 68.0.

In the three-class deployment, Salesforce executed `DootSoqlQ7TestB1031.formatFunction` at every API from 50.0 through 68.0. All 19 terminal assertions recorded `stage=query`. Reaching that stage required both system-mode inserts at line 31 to succeed. In the rollover batch Salesforce rejected the very same statements at columns 73 and 134 in all 19 deployments. The three-class manifest is at `5c5dde830e4d1d12ff5f9bb42af1484f826b1e01:grid-retriage-int6/oracle-root/manifest-chunk-06.jsonl:204`.

A second capture lease reproduced the collision at all 19 APIs. Each enum test observed `AccessLevel.LOCAL` before the rollover deployment reported the same 20 `SYSTEM_MODE` errors. The first enum and rollover receipts are at lines 11882 and 11891 of the immutable native ledger file above. The last pair is at lines 12411 and 12420. The ten-unit batch is recorded at `ledger/timing-s16-17-18-19of20.jsonl:31` and the verified return to baseline at `ledger/leases-s16-17-18-19of20.jsonl:25`.

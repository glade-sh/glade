# Site count before a community is configured

The exact replay compared one key and fixed it. Zero keys remain open in this cluster.

| Probe | API | Chunk 00 line | Salesforce | Baseline | Candidate |
| --- | --- | ---: | ---: | ---: | ---: |
| `remaining-ad16656de40a71fad395bc1f` | 54.0 | 4534 | 0 | 1 | 0 |

The scratch definition provisions Sites and Communities with Networks initially disabled. The deployed Communities setting enables Networks. The manifest includes neither CustomSite nor Network metadata. In the Apex test, Salesforce reported zero Site and Network rows. Glade's extra local Site accounted for the only difference among the 19 fields. The candidate matches the original assertion exception, including its entire message.

API 53.0 is the compile boundary. The native deployment reported three uses of `createExternalUserAsync` before its introduction at 54.0, plus one dependent-class error. APIs 50.0 through 53.0 have that diagnostic shape. APIs 54.0 through 68.0 have the same observation payload. Only the requested API 54.0 key contributes to the counts above.

The original observations occupy lines 4530–4548 of `grid-retriage-int6/chunks/chunk-00.jsonl`. The probe sources and scratch requirements are in `grid-retriage-int6/oracle-root/manifest-chunk-00.jsonl`. The independent enabled and disabled captures at APIs 62.0 and 67.0 are in `internal/apextest/testdata/conformance/site_network_test_context/org.tsv`.

On integration commit `4d7d6895a174b89f95e2755c5331dc30e6263a22`, `TestScratchSiteCountWithoutCommunity` failed with an actual Site count of one. The candidate passes the same API 54.0 assertions. Projects with dependencies or shims retain the integration seed because a standalone project inventory cannot establish which Sites those packages deploy.

The replay used `build-oracle-glade.py` for baseline `3c74e07a3c6989cfce82093fc70da502ece953a5` and the candidate, followed by `oracle-glade-fast.py` with the original chunk 00 manifest. The integration CLI returns exit code 100 for a completed failing Apex test. The temporary runner mapped that code to the historical exit code 1 only after verifying the JSON command, status, exit code, case statuses and failure count. The baseline produced identical outcomes with both runners.

Across chunk 00 lines 701, 702 and 4534, `oracle-diff.py` compared three complete outcomes. All three differed on the baseline. The candidate fixed the Site count row. The two object identity hash rows remain open.

# Reference-only class deployment

The archived deployment rejected the companion file `shadow.cls` at every API from 50.0 through 68.0. It declares `ActivationTarget`. Salesforce reported the filename mismatch on component `shadow`, with no line or column. The archive contains one error per version. See revision `012d4c263`, file `grid-retriage-int6/chunks/chunk-03.jsonl`, rows 1159–1177.

On 2026-12-02 a fresh scratch org checked the repository's `shadow.apex` inside the selected test method with the three fixture companions. Salesforce reported success for the selected wrapper and reproduced the filename error at all 19 class versions. This org also rejected the FieldServiceMobileExtension reference in both availability companions. All those diagnostics are retained in [deploy-org.tsv](../../../internal/apextest/testdata/conformance/reference_only_names/deploy-org.tsv). A separate check deployed the identical contents of `shadow.cls` under the name `ActivationTarget.cls` and compiled successfully at all 19 versions.

Glade ran the selected wrapper on the base revision with the original companion filename. The deployment rejection belongs to fixture packaging. All fresh check-only deployments used Salesforce CLI, and deletion of each scratch org was verified in its creating Dev Hub.

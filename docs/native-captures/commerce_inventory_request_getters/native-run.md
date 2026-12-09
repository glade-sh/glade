# Inventory request getter deployment

The selected test method wraps the repository's `run.apex`. Its deployment includes `R5Inv.cls` and `R5InvProbe.cls` as companions. The selected method calls neither companion. In the archived API 50.0–61.0 deployments, only `R5Inv` and its dependent `R5InvProbe` failed. Both errors point to line 10, column 330 of `R5Inv`. At API 62.0–68.0 the archive records execution. See revision `012d4c263`, file `grid-retriage-int6/chunks/chunk-02.jsonl`, rows 134–152.

On 2026-12-02 Salesforce checked these classes at each source API from 50.0 through 68.0 on a fresh scratch org using the fixture scratch definition. Salesforce returned component success for the selected wrapper at every version. The complete root and dependent diagnostics below 62.0 match the archive, including the introduction version and the dependent's inherited location. All three components compiled at and above 62.0. The component rows are in [deploy-org.tsv](../../../internal/apextest/testdata/conformance/commerce_inventory_request_getters/deploy-org.tsv).

Glade reached the selected test at all 19 versions on the base revision. The early deployment failures arise from staging the unused fixture companions. Deletion of the capture org was verified in its creating Dev Hub.

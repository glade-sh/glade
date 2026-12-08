# System-mode DML compilation

The archived native deployment has 20 diagnostics per version across five classes. The error for the selected method points to the semicolon of `insert as system seed;` on line 19, column 264. See revision `012d4c263`, file `grid-retriage-int6/chunks/chunk-05.jsonl`, rows 3143–3161. The manifest stages only the five SOQL fixture classes. Their contents match the repository fixture.

On 2026-12-02 Salesforce compiled all five classes at every API from 50.0 through 68.0 in clean Enterprise and Developer scratch orgs. In a second Developer org, adding `public class AccessLevel {}` to the same deployment reproduced every archived component, message, line and column at all 19 versions. The plain DML control `insert new Account(Name='item');` compiled in that deployment. The Developer comparisons used matching Metadata API and class versions with Salesforce CLI check-only deployment. Each created org's deletion was verified in its Dev Hub.

The clean manifest agrees with Glade. The controlled change explains the archive as an org-state difference. The archive does not identify which earlier operation supplied that state. The two Developer captures are recorded in [deploy-org.tsv](../../../internal/apextest/testdata/conformance/soql_controls_c14/deploy-org.tsv) with the extra class and plain DML control included in the second capture.

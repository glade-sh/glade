# Schema constructor controls

On 2026-12-02 Salesforce executed anonymous Apex separately at every Tooling API from 50.0 through 68.0 in a fresh Developer scratch org. For a Campaign created with Schema.getGlobalDescribe().get('Campaign').newSObject(), both get('IsActive') and get(Campaign.IsActive) were null. An explicit false was returned by the string getter and an explicit true by the field-token getter. The compiler and runtime both reported success in every run. The scratch owner deleted the org and verified deletion in the Dev Hub.

The named-test assertions and their native archive references are in [schema_new_grid.tsv](../../../internal/apextest/testdata/conformance/standard_checkbox_new_sobject_get/schema_new_grid.tsv).

On 2026-12-03, the Developer scratch org ran the original named test at source API 68.0. The runner verified the deployed class versions before invoking the test. All twelve fields in the assertion returned null. The Dev Hub confirmed deletion after capture. The 62.0 and 67.0 named observations come from the existing isTest rows in org.tsv. The fixture assertion supplies their message prefix.

# SOSL filter field access

On 2026-12-02 UTC, a fresh Developer scratch org received the Account.Note__c field and QuotedNumericAccess permission set from the soql_quoted_numeric fixture. The capture deployed one copy of SearchFieldV68.cls for each source API from 50.0 through 68.0, with the class name and ApexClass metadata version adjusted together. Each test ran without fixed search results.

The first run used the default administrator. The second ran the same 76 tests after assigning QuotedNumericAccess to that user. The observation column in internal/apextest/testdata/conformance/soql_quoted_numeric/sosl_field_access/org.tsv contains the JSON after the assertion's OBS| marker. The scratch org was deleted and its absence verified in the Dev Hub.

At 67.0 and 68.0, filtering on the ungranted field raised System.QueryException. Assigning the permission set restored the empty result. Projecting the field without a filter returned an empty result in both runs. The unquoted number produced the same literal-type error in both runs at every version.

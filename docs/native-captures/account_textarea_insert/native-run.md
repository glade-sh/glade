On 2026-12-02 UTC, the three named test methods in internal/apextest/testdata/conformance/soql_quoted_numeric/field_access/cases.tsv ran in a fresh Developer scratch org. Each helper and test class used its own source API version from 50.0 through 68.0. Version suffixes allowed the classes to coexist. Below API 57.0 the helper omitted the unused Database.queryWithBinds branch. The selected methods, Account constructor, predicates and assertion transport came from the soql_quoted_numeric project.

The metadata deployment included Account.Note__c and QuotedNumericAccess. The first Apex test run used the default administrator with the permission set unassigned. The second used the same administrator after assigning the set via the Salesforce CLI. The table retains the JSON following each OBS| assertion, including spaces inside the exception message.

The Name query is the successful insert and query control. The SOSL method filters Description without inserting an Account. At APIs 67.0 and 68.0, only the unassigned SOQL methods fail at insert. At APIs 50.0 through 66.0 both principals reach the query.

The scratch org was deleted after the second run. A Dev Hub query confirmed its active scratch org record was gone.

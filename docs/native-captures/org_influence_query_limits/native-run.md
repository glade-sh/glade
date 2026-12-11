# Campaign Influence query accounting in a plain Developer scratch org

Fixture and evidence tables are in `internal/apextest/testdata/conformance/org_influence_query_limits/`.

On 2026-12-02, both saved Apex tests under `project/` ran in a fresh Developer scratch org with default settings. For each source API from 50.0 through 68.0, each test class was deployed with that API in its ApexClass metadata and a version suffix on its class name. The bodies and assertions came from the checked-in project. The capture invoked each class's `observe` method through Tooling `runTestsSynchronous` at the same REST API. `plain-developer.tsv` uses the original class names and retains the full assertion messages after the Salesforce exception type prefix.

All 38 observations reported `System.QueryException` and zero queries charged for both `Database.query` and `Database.countQuery` in default, user and system modes. At revision `481bd97873`, the same classes in a Glade project with a plain Developer scratch definition reported one query charged on each rejection. The separate setting-enabled native controls in `org.tsv` record successful system-mode calls that charge one query.

The corrected Glade runner executed both test classes in projects with the matching source API, plain Developer scratch definition, and Tooling API version. All 38 full assertion messages matched the native rows.

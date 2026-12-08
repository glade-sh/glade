# Native capture status

**INCONCLUSIVE.** At 2026-12-01 21:41 UTC the configured Dev Hub rejected the fresh Developer scratch-org request with Salesforce CLI status `LIMIT_EXCEEDED`. A limits query reported `DailyScratchOrgs` remaining 0 of 6 and `ActiveScratchOrgs` remaining 2 of 3. A separate Dev Hub ScratchOrgInfo query for the unique request name returned zero records. No scratch org was created.

The planned route is Tooling REST `POST /services/data/v{api}/tooling/runTestsSynchronous/`, with JSON content and one named @IsTest method per request. Both the class metadata and request version are pinned to the API in `cases.tsv`. Each case calls for two independent executions at that API. Zero executions reached the test route, so there are no HTTP statuses, response headers, bodies, or native observations for these cases. The zero in the `runs` column of `org.tsv` counts completed native executions.

The fixture uses the object and permission set in the parent directory's `project`. A Standard User assigned BulkEditor can insert BulkProbe__c rows. Each row has its required name and Mandatory__c. The selected row also sets Hidden__c, which has no field grant. Each method invokes one Database.insert in USER_MODE and queries the surviving names. The control for each length and allOrNone setting omits Hidden__c. For an even list length the case table includes both central indices, with coincident positions listed once.

The observation includes every returned SaveResult in input order, each error's fields, status and complete message, or the atomic exception type, message and indexed DML details. `saved` contains the queried row names. Generated identifiers and the actor's login are omitted from the observation.

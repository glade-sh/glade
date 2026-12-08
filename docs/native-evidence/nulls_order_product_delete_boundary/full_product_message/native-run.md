# Native capture status

**INCONCLUSIVE.** At 2026-12-01 21:41 UTC the configured Dev Hub rejected the fresh Developer scratch-org request with Salesforce CLI status `LIMIT_EXCEEDED`. A limits query reported `DailyScratchOrgs` remaining 0 of 6 and `ActiveScratchOrgs` remaining 2 of 3. A separate Dev Hub ScratchOrgInfo query for the unique request name returned zero records. No scratch org was created.

The planned route is Tooling REST `POST /services/data/v{api}/tooling/runTestsSynchronous/`, with JSON content and one named @IsTest method per request. Both the class metadata and request version are pinned to the API in `cases.tsv`. Each case calls for two independent executions at that API. Zero executions reached the test route, so there are no HTTP statuses, response headers, bodies, or native observations for these cases. The zero in the `runs` column of `org.tsv` counts completed native executions.

The fixture uses the standard price book and the product and opportunity labels from the parent capture. The control deletes an unused product. The opportunity-only case links one opportunity line item. The combined case also links an order item, as in the parent capture. Each method calls Database.delete(product, false) once and records the success flag, all errors, and the number of live products with the input ID.

The fixture retains the complete error message, including whitespace and terminal punctuation. In the combined case it substitutes `<orderItemNumber>` for the generated OrderItemNumber read from the test row. The existing 120-character observations in the parent directory do not establish the suffix.

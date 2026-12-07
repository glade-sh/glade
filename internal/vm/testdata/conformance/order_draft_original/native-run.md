# Draft reduction orders and the original order's status

Salesforce accepted the Draft reduction when its original was Activated. A Draft original produced one `FIELD_INTEGRITY_EXCEPTION` on `OriginalOrderId` on both routes at every API from 50.0 through 68.0. The message began with one space and ended with a period.

```text
 You can't create a reduction order while the original order is still in Draft status.
```

## Capture

The observations span 2026-12-01T21:10:18+00:00 through 2026-12-01T21:17:38+00:00. One fresh Developer scratch org had Orders and Reduction Orders enabled. Each invocation inserted its own account, product, standard price book entry, original order and order item. The control then activated the original. Both cases inserted the same Draft reduction with `IsReductionOrder=true` and the original's ID.

Each of the 19 versions has two independent invocations per parent state per route, for 152 HTTP responses. The filenames in `cases.tsv` give the Apex fragments in execution order. The probe reported a failed SaveResult by raising an assertion with a JSON array containing the status code, verbatim message, joined fields and error count. On success it asserted that the inserted record had an ID. HTTP 200 records the execution of the request. The assertion in the response transports the DML result.

- Anonymous Apex used Tooling GET `/services/data/v{api}/tooling/executeAnonymous/` with the URL-encoded source in `anonymousBody`. A savepoint preceded the source and a rollback followed it. An unhandled observation assertion also rolls back the transaction.
- Named tests used Tooling POST `/services/data/v{api}/tooling/runTestsSynchronous/`. Each request selected exactly one method, `draft` or `activated`, in its corresponding `OrderSuffix<major>` class with `skipCodeCoverage=true`. Each class used `@IsTest(SeeAllData=true)` for standard price book access, with the same Apex fragments in its static test methods. A Tooling query independently confirmed all 19 ApexClass API versions.

A preliminary anonymous request failed authentication before execution. One API 65 named control request failed JSON parsing before execution. Successful resubmissions supplied the required observations.

## Mixed-list comparison

The existing anonymous VM test uses custom Order status values and submits two reductions together. The supplemental `mixed_list/org.tsv` contains two fresh executions of that shape at each API. The custom `OrderStatus` values and grouping strings came from `TestOrderReductionProbe`. They were deployed after the single-record grid. Each invocation checked both original status categories and the accepted list member, then reported the rejected member's exact error. Two additional API 50 requests used the built-in Draft and Activated values in the same mixed list before the custom values were deployed. All 40 observations returned the same message as the single-record insert.

The named-test evidence previously cited for APIs 62.0 and 67.0 in `nulls_order_reduction_order_lookup/draft-parent.tsv` ends partway through the DML exception. The observations here preserve the full SaveResult message.

## Response fields and cleanup

Each observation retains the HTTP status, response content type, content encoding, Salesforce API usage header and JSON response body. The UTC timestamp and API usage counters vary by request. The bodies replace record, class and log IDs with `<id>` and execution times with `<volatile>`. JSON key order and whitespace are normalized. Request IDs, cookies, authentication data and instance names are omitted. A successful insert has an empty message and fields column.

After deletion, independent Dev Hub queries found zero ActiveScratchOrg records for the created org and exactly one matching ScratchOrgInfo record with status Deleted.

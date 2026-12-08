# Bulk API 2.0 ingest and query results

Salesforce returned these responses between 21:09:23 and 21:13:47 UTC on 2026-12-01. The capture used one fresh Developer scratch org with one Field Service license and Field Service enabled. The cleanup guard deleted the scratch org. A separate Dev Hub query confirmed that its active scratch registration was gone.

The Shift and WorkOrderLineItem insert controls in `fieldservice_ingest_routes_test.go` supplied the two standard objects. Both received a unique text external ID named CaptureKey__c, length 60, with read and edit access for the scratch user. Shift seeds had StartTime and EndTime one hour apart on 2027-01-04. Each line item belonged to a fresh WorkOrder without a price book.

Each case ran twice with a fresh job and fresh seed records. The primary matrix ran independently at 62.0 and 67.0. The same-route controls updated an existing record, matched an existing key or Id, deleted a live record, and read an entire query result. Mixed jobs included successful and rejected rows. The absent Id belonged to a separately created and soft-deleted record of the same type. The two update rows started with non-null values. Separate sObject GETs after completion and abort checked the stored values.

The CRLF case uploaded a fully quoted header and a value containing a comma and quotation marks. The LF cases used unquoted upload headers. The query jobs read an ordered two-record selection. Page two used the locator returned by page one. Separate probes supplied malformed and numeric locators. WorkOrderLineItem external-key upserts isolated matched rows and new rows with a present or absent parent, singly and together.

The Shift update and query controls at 63.0 through 66.0 bisected the ingest result Content-Type change at 65.0. Extra single-column query jobs used lowercase `id` at 47.0 through 68.0 to resolve the existing historical query CSV expectations. Each additional control also ran twice.

Each `org.tsv` row contains the method, path relative to the version root, input, response status, Content-Type, Sforce-Locator, Sforce-NumberOfRecords, and response body. Empty header cells indicate absence. JSON strings encode CSV, including the header, quoting, exact line terminators and final newline. JSON objects and arrays retain field names, values and types with insignificant whitespace removed. The two runs are numbered independently. Consecutive polls with identical normalized responses are collapsed. The intermediate asynchronous states and polling frequency depend on scheduling.

Angle-bracket placeholders replace job, user, record and parent IDs, job timestamps, durations in milliseconds, opaque locators and support error IDs. Synthetic external keys have their per-run uniqueness prefix removed. Relative paths retain links to the corresponding placeholders. The two pagination headers remain distinct from CSV fields. Each job's create and terminal responses are recorded separately.

## Completion at API 50.0 through 68.0

A second disposable Developer scratch org supplied the missing observations on 2026-12-01. The first and last recorded job timestamps were 21:34:44 and 21:43:56 UTC. Each Metadata API version deployed the two external ID fields and their permission set successfully. The session assigned that permission set to the scratch user. Each new probe and control used its listed REST API version throughout, including seed creation, ingest or query, polling, result retrieval and record readback.

The full matrix contains 32 probe/object pairs per version with two independent runs per pair, for 1,216 runs across the 19 versions. Previously captured rows remain at their original line numbers. The additional runs include the single-column query control for WorkOrderLineItem. The three Shift controls from 47.0 through 49.0 remain in the historical fixture.

| API | Retained runs | Added runs | Metadata components deployed |
| --- | ---: | ---: | ---: |
| 50.0 | 2 | 62 | 3 |
| 51.0 | 2 | 62 | 3 |
| 52.0 | 2 | 62 | 3 |
| 53.0 | 2 | 62 | 3 |
| 54.0 | 2 | 62 | 3 |
| 55.0 | 2 | 62 | 3 |
| 56.0 | 2 | 62 | 3 |
| 57.0 | 2 | 62 | 3 |
| 58.0 | 2 | 62 | 3 |
| 59.0 | 2 | 62 | 3 |
| 60.0 | 2 | 62 | 3 |
| 61.0 | 2 | 62 | 3 |
| 62.0 | 62 | 2 | 3 |
| 63.0 | 6 | 58 | 3 |
| 64.0 | 6 | 58 | 3 |
| 65.0 | 6 | 58 | 3 |
| 66.0 | 6 | 58 | 3 |
| 67.0 | 62 | 2 | 3 |
| 68.0 | 2 | 62 | 3 |


Completed mixed delete jobs return an empty `sf__Id` for the deleted-record failure through 52.0. From 53.0 onward they also return the input Id in `sf__Id`. Both objects retain the input Id in the uploaded Id column and return the same error text. Ingest polling adds `isPkChunkingSupported` at 60.0. Ingest CSV responses add the UTF-8 charset parameter at 65.0. These differences recurred in the independent runs.

### Retried setup requests

The following seed attempts stopped before a Bulk job was created. Each listed run was repeated with fresh records and reached its terminal Bulk state. The table records the rejected HTTP requests and their scrubbed responses.

| API | Object | Probe | Run | Method and path | Input | Status | Content-Type | Body |
| --- | --- | --- | ---: | --- | --- | ---: | --- | --- |
| 50.0 | WorkOrderLineItem | abort | 2 | POST sobjects/WorkOrderLineItem | `{"WorkOrderId":"<parent>","CaptureKey__c":"first"}` | 400 | application/json;charset=UTF-8 | `[{"message":"duplicate value found: <unknown> duplicates value on record with id: <unknown>","errorCode":"DUPLICATE_VALUE","fields":[]}]` |
| 50.0 | WorkOrderLineItem | delete | 1 | POST sobjects/WorkOrderLineItem | `{"WorkOrderId":"<parent>","CaptureKey__c":"first"}` | 400 | application/json;charset=UTF-8 | `[{"message":"duplicate value found: <unknown> duplicates value on record with id: <unknown>","errorCode":"DUPLICATE_VALUE","fields":[]}]` |

The HTTP client received 502 during WorkOrderLineItem upsert-id-control run 2 at 58.0. A fresh job completed that run.

The cleanup guard deleted the scratch org. An independent query on its provisioning Dev Hub confirmed zero active scratch registrations for the generated signup.

## Same-version ingest cleanup

A fresh Developer scratch org with Field Service enabled returned the supplemental `cleanup-*` rows. At each API from 50.0 through 68.0, one Shift and one WorkOrderLineItem job per write operation (update, upsert by Id, and delete) were created and exercised at the same version. Deleting an open job returned 400 with `API_ERROR`. Aborting it returned 200 with state `Aborted`. Deleting the aborted job returned 204 with an empty response.

## Padded WorkOrderLineItem external key

Two jobs per API at 62.0 and 67.0 used the same external key with spaces on both sides and omitted `WorkOrderId`. Each job updated its existing line item. The success CSV identified the existing row, marked it as an update, and echoed the padded input. A separate sObject GET returned the new subject. The capture replaces unique seed keys with `first`.

## Field Service insert failure headers

At 62.0 and 67.0, two Shift jobs uploaded unquoted StartTime and EndTime columns with equal times. Two WorkOrderLineItem jobs at each version uploaded unquoted WorkOrderId and PricebookEntryId columns. Each line-item job uploaded a row without an entry and a row with an entry from a different price book than the work order. All rows failed. Each failedResults response quoted `sf__Id` and `sf__Error` and preserved the unquoted upload column names. The assertions in `fieldservice_ingest_routes_test.go` compare the full CSV bodies with both captures at each version. The first WorkOrderLineItem diagnostic in each row includes the Product ID label.

The scratch org used for the three supplemental captures was deleted, and the subsequent org listing confirmed its removal.

## WorkOrderLineItem workflow changes the external key

Two independent Bulk 2.0 jobs at each API from 50.0 through 68.0 used a fresh WorkOrderLineItem with a unique CaptureKey__c. The first CSV row supplied the existing key and set Subject to Glade First. An active workflow on that subject appended `-new` to CaptureKey__c. The second row supplied the new key and set Subject to Glade Second. Both omitted WorkOrderId.

In all 38 jobs, the first row updated the existing record and the second row failed with `INSUFFICIENT_ACCESS_ON_CROSS_REFERENCE_ENTITY`. Separate sObject GETs showed the renamed key and Subject Glade First. The `workflow-key-upsert` rows normalize the original key to `first` and its renamed value to `first-new`.

The probe scratch org was deleted and the subsequent org listing confirmed its removal.

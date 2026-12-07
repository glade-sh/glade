# Field Service saved Apex captures

The approved Field Service fixtures record Developer scratch-org observations.
The source column of each `l1_fieldservice_*/org.tsv` identifies the recorded route, feature context, or earlier native fixture. Each row carries the Apex API version, outcome, message, and reported fields. Matching Apex probes are in the same directories.

The WorkOrderLineItem rows for `queriedProductAfterEntryUpdate` record the response when an update supplies a stale queried `Product2Id` alongside a changed `PricebookEntryId`. The separate maintenance-date fixture records both work-order object types, including successful writes with a date and errors on the exposed field when a maintenance plan is supplied without a date.

- [Work order rows](../../../internal/apextest/testdata/conformance/l1_fieldservice_work_order/org.tsv)
- [Maintenance date rows](../../../internal/apextest/testdata/conformance/l1_fieldservice_maintenance_date/org.tsv)

# WorkPlan WorkOrder lookup conflict

Captured on 2026-11-26 from 15:32:10 to 15:32:46 UTC in a fresh Developer scratch org with Field Service enabled. The saved observer and test classes were deployed at Apex API 62.0 and 67.0. At each API, saved-code Execute Anonymous and `@IsTest` ran the same synthetic bulk insert with partial success enabled. The matching lookup saved. The different lookup returned `FIELD_INTEGRITY_EXCEPTION` on `WorkOrderId`, with the field label appended to the Execute Anonymous error message.

The [source and observations](../../../internal/apextest/testdata/conformance/nulls_order_workparent_lookup/tier2/workplan-order-conflict/org.tsv) contain only synthetic inputs and projected outcomes. The scratch org was deleted and its removal verified.

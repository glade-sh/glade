# Remaining native probes

| Query shape | Captures needed |
| --- | --- |
| Explicit WITH SYSTEM_MODE | Omitted child lookup population, direct read, stale save, explicit assignment, and exact-case and casing-variant toLabel aliases on both execution routes, APIs 50–68 |
| Default access | Omitted lookup and stale save on both routes, plus exact-case Contact aliases at APIs 60, 62, and 67 |
| Non-test saved Apex | The static USER_MODE population and stale-write cases captured in saved @IsTest |
| Static WITH USER_MODE, Execute Anonymous | Omitted Contact lookup outside API 68 and omitted Opportunity lookup across the window |
| WITH USER_MODE stale saves | Contact outside API 68, Opportunity across the window, explicit null assignment, and Database.update variants |
| WITH USER_MODE label aliases | Lowercase Contact DML outside APIs 67 and 68; other collisions and dynamic routes beyond the API 61 Opportunity capture |
| Other child lookup projections | Custom relationships, nested child queries, child LIMIT or OFFSET, and permission-denied lookups |

Where a route gains a readable implicit lookup through the saved-test or API 61
dynamic captures, the lookup requires an explicit assignment to enter DML unless
the existing runtime already wrote it or native confirmed the implicit write.
The API 68 Contact capture confirms the implicit write and source restoration.

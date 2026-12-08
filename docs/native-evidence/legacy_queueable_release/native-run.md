# Legacy Queueable rollback and release

Captured on 2026-11-28 in a temporary Developer Edition Salesforce scratch org.
The saved Queueable and its saved test both used each source API from 50.0
through 59.0. The test installed an HTTP mock that returned status 204 and
enqueued the job between `Test.startTest()` and `Test.stopTest()`. The
Queueable rolled back and released its sole savepoint before sending.

All ten versions raised the pending-work `System.CalloutException` from
`Http.send`. The synchronous saved helper is the accepted control in grid int6
case W06 (remaining-339a1cfc8c9ff6e50540db3b). An anonymous entry point cannot
reproduce a Queueable dispatched by `Test.stopTest()`.

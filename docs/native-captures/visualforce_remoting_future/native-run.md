# Visualforce remoting future capture

Captured on 2026-12-04 on Salesforce at Visualforce and Apex API 59.0 and 67.0.
Each version used a synthetic page and a controller with the Apex source in
`TestVisualforceRemotingRunsFutureAfterAction`. The fixture started with no
Account matching the submission tag.

The page invoked `submit` through `Visualforce.remoting.Manager.invokeAction`
with buffering disabled and recorded the callback status and result. After
the callback, a SOQL query polled for the Account with the submission tag and
recorded its Description. The Description distinguishes a future execution
from an inline write using `System.isFuture()`.

This item remains open. Rejected actions could
leave queued jobs or run their futures during a later action in the batch.
Copy `internal/server/testdata/visualforce_remoting_future/native_replay_test.go`
into `internal/server` to run the original assertions.

# Visualforce remoting Queueable capture

The original capture commit `bb2f57c826` records successful and failing
Queueable submissions at APIs 50.0, 62.0 and 68.0. Its test contains the
synthetic `RemoteDrain` controller and the `Remote` Visualforce page.
[Replay source](../../visualforce_remoting_async_drain_test.go) and [observed rows](org.tsv).

## Replay

1. Set the class and page metadata to the API in the row. Open the page with
   a user who can invoke the remote action. Use a fresh Account tag per call.
2. Invoke `RemoteDrain.submit(tag, fail)` through `Visualforce.remoting.Manager`.
   Pass `false` for a success row and `true` for a failure row. Record the
   callback status and returned job ID.
3. Query `AsyncApexJob` by the returned ID until it reaches a terminal status.
   Query the Accounts named `D-<tag>` and `Q-<tag>` and record their descriptions.
   In the TSV, `D-action` denotes the submitting action's Account.
   `Q-seesAction=1` denotes the callback's Account and its count of matching
   submission Accounts.

## Cleanup evidence

The original commit includes the six observations and the replay source.
It contains no deletion receipt or post-deletion Dev Hub query for this org.
Deletion of the original scratch org is unverified.

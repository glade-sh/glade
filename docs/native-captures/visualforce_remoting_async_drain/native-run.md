# Visualforce remoting Queueable capture

The six Salesforce observations in
`internal/server/testdata/visualforce_remoting_async_drain/org.tsv` were recorded in commit
`bb2f57c8262fd8923444d50b26f15bc097a2d6b5` with the controller in
`TestVisualforceRemotingAsyncWritesSurviveRestart`.
The same six observations are preserved in
`internal/apextest/testdata/conformance/visualforce_remoting_async_drain/org.tsv`.

At API versions 50.0, 62.0, and 68.0 the page called `submit` through
`Visualforce.remoting.Manager` for both a successful and a throwing
Queueable. The capture recorded the remoting response status, queried the
returned job ID for its terminal status and job type, and queried the
Accounts for that submission tag. The Go test compares those observations
with the live server and with SQLite before close and after reopening.

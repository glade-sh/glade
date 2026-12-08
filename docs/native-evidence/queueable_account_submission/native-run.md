# Account readback after submission

Both queueable methods returned from `Test.stopTest()` with one job matching the enqueue ID. Its status was `Completed`, its error count was zero, and the matching Account count was one. The synchronous insert also produced one matching Account. The three named methods passed on Salesforce and on Glade at `e15f33b0d4587649bac58b319829bd2ef8fb708f` at all three source API versions. [Native rows](../../../internal/apextest/testdata/conformance/queueable_account_submission/org.tsv)

## Controls and configuration

The fresh Developer Edition scratch org used standard business Accounts and the checked-in scratch definition with an empty feature list. Account describe omitted `IsPersonAccount` and the Tooling API returned zero Account triggers. The only deployment consisted of the three synthetic Apex classes. Each method ran with `SeeAllData=false` and asserted that the readback query returned zero before submission.

| Method | Action and post-stop readback |
| --- | --- |
| `directEnqueue` | Enqueue `ProbeInsertAccount` directly. Query its returned job ID and count Accounts named `Async example result`. |
| `controllerSubmit` | Insert a fixture, bind the submitted name on a controller instance and call `submit()`. The queueable carries the submitted name into its execute method. Read back by name while excluding the fixture ID. |
| `synchronousInsert` | Insert the same Account directly between start and stop. Count by the same name. The job columns in this row are inapplicable. |

## Reproduction

Run from the fixture project. Set `sourceApiVersion` in `sfdx-project.json` and `apiVersion` in all three class metadata files to the API under test. Enable Apex debug logging at DEBUG for the scratch test user to collect the `SUBMISSION_ROW` messages. Each asynchronous row records the route, matching job count, status, error count and matching Account count. The native test logs reported the following API versions and start times on 2026-11-30 UTC.

| API | First observation | Repeat with job count, status and error assertions |
| --- | --- | --- |
| 62.0 | 08:17:34 | 08:21:47 |
| 67.0 | 08:18:05 | 08:22:00 |
| 68.0 | 08:18:36 | 08:22:12 |

```sh
sf project deploy start --source-dir force-app --target-org "$probe_org" --api-version "$api" --wait 5
sf apex run test --class-names ProbeSubmissionTest --target-org "$probe_org" --synchronous --api-version "$api" --json
glade test --project . --class ProbeSubmissionTest --no-cache --no-progress --json
```

The repeated run used the Apex assertions in this fixture. All nine native method executions and all nine pinned Glade executions passed that comparison. Tooling API queries confirmed the deployed version of all three classes for each repetition.

## Local checks

The following commands passed on the pinned tree with Go 1.27.4 and `CGO_ENABLED=1`. Both selected Go tests ran. The capture added Apex testdata and documentation only, so the changed Go file list for `gofmt` was empty.

```sh
go build -p 2 ./...
go vet -p 2 ./...
go test -p 2 -count=1 -timeout=0 -run '^(TestRunDrainsQueueableAtStopTest|TestRunDrainsQueueableWithMultiMethodCloneIsolation)$' ./internal/apextest
```

The additional `go test -p 2 -count=1 ./internal/repoguard` check flagged the initial location of this report. After moving the report into `docs/native-evidence`, a focused rerun of `TestNoCampaignTextInSourceAndTestdata` and `TestPublicReleaseData` passed the location check. The release-data check returned the same four findings on the candidate and the untouched pinned tree. All four concerned existing files.

The scratch org was deleted after capture. The matching active scratch org count on the Dev Hub went from one before deletion to zero afterwards.

## Remaining observation

The reported controller's entry point, submission inputs, enqueue conditions, readback predicate and feature settings were unavailable. To locate its first divergence, reproduce those details in an owned named Apex test at the affected source API. Record the pre-submit count, whether the controller enqueued work, the job status and error count when available, and the post-stop non-fixture Account count. Repeat the direct enqueue and synchronous insert under the same configuration.

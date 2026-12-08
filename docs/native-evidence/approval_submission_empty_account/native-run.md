# Account approval submission

On 2026-11-30 between 08:13 and 08:17 UTC, Salesforce executed the 18 cases in `cases.tsv` through anonymous Apex and saved `@IsTest` methods at API 62.0, 67.0, and 68.0. The first 108 rows in `org.tsv` record those observations by route and version.

## Configuration and invocation

A fresh Developer Edition scratch org used the parent fixture's `scratch.json` with default features and settings. The running user owned each synthetic Account. The first two groups ran before any approval metadata deployment. A SOQL count over all Account ProcessDefinition rows returned zero. The default group set only the object ID. The unknown group also called `setProcessDefinitionNameOrId('No_Such_Process')`.

For the positive control, the only approval metadata deployed was the parent fixture's `Account.Owned_Active.approvalProcess-meta.xml`. Its entry formula is TRUE and it routes to the owner. The active group used the default lookup. The same definition count then returned one.

For each group, bind the matching string to `lookup` before the body in `submit.apex`. Each iteration inserts a fresh Account. The anonymous command was `sf apex run --api-version <version> --file <probe> --target-org <scratch>`. It emitted each entry in `observed` with `System.debug('PROBE|' + row)`. The saved test method called the same probe and transported the six rows through `System.assert(false, 'PROBE_ROWS:' + String.join(observed, ';'))`. The test class metadata and the `sf apex run test --synchronous --tests <class.method> --api-version <version>` command selected the indicated API. The capture decoded log escaping and split only the marked observation fields. The null guard around `getErrors()` was added for the successful control.

## Results

With zero definitions, omitted and true `allOrNone` threw a DmlException. False returned an unsuccessful ProcessResult with one Database.Error. Both lookup forms and both request shapes yielded `NO_APPLICABLE_PROCESS`. After each call the target had zero ProcessInstance, ProcessInstanceWorkitem and ProcessInstanceStep rows. With the active process, every submission succeeded and produced one of each. A separate query after the anonymous transactions committed counted 18 instances, 18 work items and 18 steps, matching the 18 successful anonymous submissions. The scratch org was deleted and the hub returned zero matching active scratch orgs.

## Pinned comparison

The anonymous probe on `e15f33b0d4587649bac58b319829bd2ef8fb708f` matched all 54 native anonymous observations. An independent API 67.0 `glade exec --db` run executed the short scalar probe without a preceding metadata query. Default and unknown lookups both caught the same DML status. Reopening the database found zero ProcessInstance, ProcessInstanceWorkitem, ProcessInstanceStep and ProcessInstanceHistory records. Compared with an insert-only control, only the number of synthetic Accounts differed.

In the pinned VM, `approvalProcessDefinitionForRequest` returns an empty lookup. `approvalProcessSubmitRequest` handles it before the instance, work item, step and history writes. The native comparisons exercise the scalar and list error envelopes through the CLI and the selected project test. The synthetic did not reproduce an error translation discrepancy.

## Local verification

The following commands passed with CGO enabled. The CLI replay also passed from a clean Git archive.

```sh
gofmt -l internal/gladecli/approval_submit_missing_process_native_test.go
go build -p 2 ./...
go vet -p 2 ./...
go test -p 2 -timeout=0 ./internal/gladecli -run '^TestApprovalSubmitMissingProcessNativeConformance$' -count=1
go test -p 2 ./internal/apextest -run '^(TestApprovalSubmissionNativeConformance|TestExceptionReportNativeConformance)$' -count=1
go test -p 2 -timeout=0 ./internal/vm -run '^TestExecApprovalProcessLocalEngine' -count=1
```

The additional `go test -p 2 ./internal/repoguard -count=1` check reported four mailbox findings in existing notices and licenses. An isolated `-run '^TestPublicReleaseData$'` run reported the same four locations on the pinned parent and the capture branch. The branch diff passed the leak scanner's pattern checks. Its optional private denylist was unavailable.

## Foreign-process follow-up

On 2026-11-30, a new Developer Edition scratch org deployed only the active
Account approval process. The same probe submitted a fresh Contact in each
mode and selected the Account process by developer name or 15-character
ProcessDefinition ID. The process was present in the definition count for
every row. The anonymous and saved test routes used API 62.0, 67.0, and 68.0,
with the same invocation and observation format described above.

The 72 additional rows in `org.tsv` all report `NO_APPLICABLE_PROCESS`.
Omitted and true `allOrNone` threw a DmlException. False returned an
unsuccessful ProcessResult. Every submission left zero instances, work items,
and steps for its target. The scratch org was deleted.

The original 108-row replay passed on base `b19389e6e` with only the pinned
test and fixtures applied. With the expanded test and fixtures applied to
that same base, all 12 foreign-process groups failed with an unsupported
hosted-routing error. Filtering definitions by the target record's object
allows the ordinary missing-process handler to produce the captured envelope.

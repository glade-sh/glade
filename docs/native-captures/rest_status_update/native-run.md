# Account description after an Apex REST update

Salesforce and Glade at `e15f33b0d4587649bac58b319829bd2ef8fb708f` matched on all nine rows in the [native rows](../../../internal/apextest/testdata/conformance/rest_status_update/org.tsv). At Apex 62.0, 67.0 and 68.0, the handler returned 204 and a new query returned `Updated`. Direct DML on the same Account returned a successful SaveResult and the same queried description.

## Native capture

The capture ran on 2026-11-30 UTC in a fresh Developer Edition scratch org. The scratch definition requested no optional features or settings. The scratch administrator ran the probes with standard Account fields. The only deployed metadata was the two synthetic Apex classes in the [fixture project](../../../internal/apextest/testdata/conformance/rest_status_update/project).

For each version, set the project source API and both ApexClass metadata versions to the version under test. Deploy the classes and run `sf apex run test --tests ProbeStatusTest.captureStatus --synchronous` against the scratch org. The single selected method passed at each version. The assertions verified the six values recorded for the handler and direct DML rows at 16:16:25, 16:16:31 and 16:16:37 UTC respectively.

The method queried the inserted Account before invoking the handler. It then queried the result, rolled back to a savepoint after the insert and queried again to verify that the same Account had a null description. It called `Database.update(record, false)` on that ID and queried the field once more. The status code belongs to the handler. The direct DML row records the actual SaveResult flag.

For the HTTP rows, create a separate Account with the same name and read its description. Send a JSON body containing its ID to `PATCH /services/apexrest/SyntheticStatus/` with content type `application/json`. Record the wire response code, then read the Account again in a separate request. Each request returned 204 and the subsequent read returned `Updated`. The scratch org was deleted and its Dev Hub reported zero matching active scratch orgs.

## Pinned Glade comparison

Build the CLI from the pin. From the fixture directory, run the project at each of the three source versions with the command below. The CLI's REST context was 68.0 for all three runs. Each selected one method and passed all six assertions.

```sh
glade test --project project --no-serve --no-cache --class ProbeStatusTest \
  --method captureStatus --runtime-rest-api-version 68.0 --json
```

The same HTTP sequence against a fresh loopback `glade server --project project` at each version returned 204 and persisted `Updated`. These rows cover the single-record SaveResult and 204 response.

## Bulk update count

On 2026-12-01 UTC a fresh Developer Edition scratch org reran the original Apex test and PATCH at APIs 62.0, 67.0 and 68.0. Both matched the original capture. The bulk probe used a list with two inserted Account IDs and one null ID. It extracted the status from the last segment of `RestContext.request.requestURI`, called `Database.update(accounts, false)`, and returned the count of successful SaveResults. The Apex test and anonymous block asserted both the returned count and the number of persisted descriptions. Each compiled and recorded 2 for both counts at all three APIs. The test and anonymous runs started at 00:57:59, 00:58:07 and 00:58:14 UTC, respectively.

The HTTP captures started at 00:59:34, 01:00:11 and 01:00:49 UTC, respectively. For each request, create two Accounts with null descriptions, PATCH the path in `cases.tsv` with a JSON array containing the two IDs and a null, and read each Account again. Salesforce returned HTTP 200 with count 2 and persisted both updates for `/Updated` both with and without `?mode=count`. It returned count 0 and persisted zero updates for `/Unknown?mode=count`. The scratch org was deleted after capture.

The original Glade base and the fetched trial base `b19389e6` returned HTTP 200 with count 0 and persisted zero updates for `/Updated?mode=count` at each version. Both matched the other rows. `TestApexRestUpdateCountNativeConformance` failed for exactly the three query-bearing update rows before the fix. It replayed all nine bulk PATCH rows successfully after the fix.

The fixed CLI matched all captured rows at all three APIs. Wildcard REST handlers receive the dispatch path through `requestURI` and query values through `params`. The original `ProbeStatusTest.captureStatus`, the bulk `ProbeStatusCountTest.captureUpdateCount`, and the anonymous block also passed in Glade at each API.

## Original verification

These commands passed with Go 1.27.4 and CGO enabled. The named Go tests cover the Apex runner, HTTP dispatch and VM REST context. The capture changed no Go files.

```sh
go build -p 2 ./...
go vet -p 2 ./...
CGO_ENABLED=1 go test -p 2 -timeout=0 ./internal/apextest ./internal/server ./internal/vm \
  -run '^(TestDatabaseUpdateOptionsNativeConformance|TestApexRestDispatchExecutesProjectResource|TestExecRestContextRequestAndResponseShapes)$' -count=1 -v
```

The repository layout check passed with the report in `docs/native-captures`. The separate `TestPublicReleaseData` guard reported four mailbox entries in pre-existing license notices. Running `go test -p 2 ./internal/repoguard -run '^TestPublicReleaseData$' -count=1` on the pinned tree and the capture tree produced the same four file and line findings.

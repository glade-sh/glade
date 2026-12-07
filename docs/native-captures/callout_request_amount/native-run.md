# Request body amount on the named Apex test route

Native Apex and Glade at `e15f33b0d4587649bac58b319829bd2ef8fb708f` produced the same request body for the literal and queried amounts. In the unset control, the settings contained the same endpoint and field name. The selected field and the Decimal passed to the constructor were both null. Calling `setScale(2)` raised `System.NullPointerException` before a mock could receive a request.

| Amount source | Queried amount | Constructor argument | Result | Mock calls |
| --- | --- | --- | --- | --- |
| Literal Decimal | 12.34 | 12.34 | `{"amount":"12.34"}` | 1 |
| Configured currency field | 12.34 | 12.34 | `{"amount":"12.34"}` | 1 |
| Same field left unset | null | null | `Attempt to de-reference a null object` | 0 |

The evidence covers a writable, nullable currency field. A transaction field populated by a formula, automation, or a licensed feature needs its own capture of the field value after SOQL and before body construction.

## Native capture

The test ran on 2026-11-30 in a fresh Developer Edition scratch org supporting API 68.0, with an empty scratch feature list. The deployed hierarchy setting held the synthetic endpoint and the amount field name. The transaction object had one optional Currency(16,2) field without a default. Each method inserted its own settings and transaction, then read the org defaults and queried the transaction by ID. The two successful cases dispatched only to the registered `HttpCalloutMock`.

The class and project source API and the CLI request API were set to the version in each row. The test user had the deployed `RequestAmountAccess` permission set assigned. The captured runs started at 10:26:35 UTC (62.0), 10:26:45 UTC (67.0) and 10:26:55 UTC (68.0). All three methods passed at each version.

These commands ran from the fixture project with the capture scratch org as their target.

```sh
sf project deploy start --source-dir force-app --api-version "$api"
sf org assign permset --name RequestAmountAccess
sf apex run test --class-names RequestAmountTest --synchronous --api-version "$api"
sf apex get log --log-id "$log_id"
```

The permission set was assigned once. The last two columns of the capture table preserve the pre-construction and outcome debug messages from each method. Salesforce log transport encoded pipe characters as `&#124;`, decoded in the table. The input message records the source, settings endpoint, configured field name, queried Decimal and constructor argument, in that order. The result records the body or exception and the mock invocation count. [Captured rows](../../../internal/apextest/testdata/conformance/callout_request_amount/org.tsv)

An earlier control omitted the permission assignment. All three methods reached the constructor at API 62.0. At APIs 67.0 and 68.0, each method failed during the transaction insert with `System.DmlException` and the message `Operation failed due to fields being inaccessible on Sobject RequestTransaction__c, check errors on Exception or Result!`. Those runs produced no request-body observations at the two higher APIs. After the final capture, scratch deletion succeeded and the Dev Hub active-scratch-org query went from one matching record to zero.

## Pinned Glade comparison

The CLI was built from the pin with CGO enabled. The fixture's `glade.yml` assigns the same permission set to the test user. The CLI selected three methods and reported three passes at each source API.

```sh
glade test --project "$project" --class RequestAmountTest --runtime-rest-api-version 68.0 --json
```

Omitting the assignment reproduced the native setup control on the pin. The named Go test compares both messages from every method against the native rows.

## Local validation

With Go 1.27.4 and `CGO_ENABLED=1`, `go build -p 2 ./...` and `go vet -p 2 ./...` passed. `gofmt -l internal/apextest/callout_request_amount_conformance_test.go` returned no paths. The following replay passed at all three API versions and compared all nine pairs of input and result messages.

```sh
CGO_ENABLED=1 go test -p 2 ./internal/apextest -run '^TestCalloutRequestAmountNativeConformance$' -count=1
```

The repository guard reported four personal-mailbox findings in third-party license notices. Running `go test -p 2 ./internal/repoguard -run '^TestPublicReleaseData$' -count=1` on the pin reproduced all four at the same lines. The capture passed the repository check for fixture placement.

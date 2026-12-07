# Batch publication and Account marker

Salesforce rejected the supplied `Database.Batchable<Account>` declaration at source APIs 62.0, 67.0, and 68.0 under both PublishImmediately and PublishAfterCommit. Its query locator cannot satisfy the required `Iterable<Account>` return type. The named test could not start. The pinned Glade runner reported the same compilation error in all six configurations.

The executable control changes the implemented interface to `Database.Batchable<SObject>`. It keeps the query locator, `List<Account>` execution scope, ID bind, publish assertion, and batch size of one. All 30 native observation rows matched Glade at `e15f33b0d4587649bac58b319829bd2ef8fb708f`.

| Named method | First visible Account.Description | Subscriber principal | DTO after final delivery |
| --- | --- | --- | --- |
| batchExecute | On return from stopTest | AutomatedProcess | Received marker |
| directPublish | On return from stopTest | AutomatedProcess | Received marker |
| directDelivery | On return from deliver before stopTest | AutomatedProcess | Received marker |
| directSubscriber | On return from direct handler call | Standard test user | Received marker |
| noPublication | Absent throughout | Handler never invoked | System.NullPointerException |

## Native run

Captured on 2026-11-30 between 14:59 and 15:03 UTC in a fresh Developer Edition scratch org. The only custom object was the deployed high-volume `ProbeEvent__e`, with `RecordId__c` defined as Text(18). The after-insert Apex trigger invoked the handler. A Tooling API query returned zero PlatformEventSubscriberConfig records. The scratch definition requested no optional features, settings, or permission sets. Deletion was verified on the Dev Hub.

The checked-in project contains the executable API 68.0, PublishAfterCommit configuration. For each entry in cases.tsv, set the project source API, class and trigger metadata API versions, and event publish behavior to the values in the row. For accountQueryLocator, replace only `Database.Batchable<SObject>` in the batch declaration with `Database.Batchable<Account>`. Attempt its deployment before deploying the executable control. From the project directory, with the scratch org selected, the capture commands are

```sh
sf project deploy start --source-dir force-app --wait 8 --json
sf apex run test --class-names ProbeDeliveryTest --synchronous --api-version "$api" --json
```

The fixture and captured rows are available in the [project](../../../internal/apextest/testdata/conformance/batch_execute_event_delivery/project), [case table](../../../internal/apextest/testdata/conformance/batch_execute_event_delivery/cases.tsv), and [native observations](../../../internal/apextest/testdata/conformance/batch_execute_event_delivery/org.tsv).

The five named methods each seed a new Account. They assert that its description is absent before starting the test. The marker records the writer's user type and whether its ID matches the seed creator. Only directDelivery calls deliver between the immediate and beforeStop observations. Every method queries the Account after stopTest and after final delivery, then passes the description to a synthetic DTO that calls String.trim(). The final intentional assertion transports the method's observations in its failure message. In org.tsv, firstVisible is the earliest sampled phase with a marker.

## Pinned comparison

Ran the executable control through the project test runner at the same six source configurations. Compared every transported field for all five named methods. For the rejected declaration, selected batchExecute alone and checked the dependency diagnostic before execution.

```sh
glade test --project . --no-cache --class ProbeDeliveryTest --json
glade test --project . --no-cache --class ProbeDeliveryTest --method batchExecute --json
```

## Local validation

Both `CGO_ENABLED=1 go build -p 2 ./...` and `CGO_ENABLED=1 go vet -p 2 ./...` passed. The three related runner tests passed with the following selection. The capture adds Apex, metadata, and observation files, so gofmt had no changed Go files to format.

```sh
CGO_ENABLED=1 go test -p 2 -count=1 -run '^(TestBatchableStartOrgConformance|TestStopTestEventDeliveryOrgConformance|TestStopTestDeliversEventsPublishedByAsyncWorkAfterThePublisher)$' ./internal/apextest
```

`CGO_ENABLED=1 go test -p 2 -count=1 ./internal/repoguard` reported four personal-provider mailbox findings in pre-existing third-party notices. Its only failing test was TestPublicReleaseData. Running that test alone on the pinned commit reproduced the same four findings at the same lines.

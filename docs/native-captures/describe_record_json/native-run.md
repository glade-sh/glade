# Describe-driven Account JSON

The pinned build at `e15f33b0d4587649bac58b319829bd2ef8fb708f` matched all 12 native rows when the runtime REST version matched the scratch org. The first field that changed between projections was `record.Name`. Selecting it yielded `"Example"`. Omitting it removed the member entirely. Both describes returned `Account` and exposed a field named `Name`.

## Native capture

Captured on 2026-11-30 at 14:41 UTC in a fresh Developer Edition scratch org with an empty namespace, default settings, no optional features requested and no custom schema or packages deployed. The Account describe exposed neither `IsPersonAccount` nor `CurrencyIsoCode`. The only deployed metadata was the three synthetic test classes. After deletion, the Dev Hub returned zero matching active scratch orgs.

At each source API (62.0, 67.0, 68.0), `sf apex run --api-version <api> --file probe.apex` ran the anonymous case. The same body was deployed inside the static `@IsTest` method `DescribeProjection{version}Test.capture` with matching class metadata. `sf apex run test --tests <class>.capture --synchronous --api-version <api>` selected and passed one method per API. Each method's two rows came from the log linked by its `ApexTestResult.ApexLogId`. Anonymous rows came from the execution log. All six executions observed REST v68.0 in the record URL.

Each execution inserts one synthetic Account and queries that same Id twice. The probe checks Id equality before replacing the inserted Id with `<id>` in each captured string. The `org.tsv` observation column contains decoded debug payloads. The member order inside each serialized string is preserved. [Native rows](../../../internal/apextest/testdata/conformance/describe_record_json/org.tsv)

## Structural and ordering comparisons

| Control | Queried Id and Name | Queried Id only |
| --- | --- | --- |
| Parsed objectName | Account | Account |
| Name in describe | Name | Name |
| Name in populated fields | true | false |
| Name in parsed record | Example | absent |
| Parsed Id equals inserted Id | true | true |

On the named route at all three APIs, the raw map output with Name was

```json
{"record":{"attributes":{"type":"Account","url":"/services/data/v68.0/sobjects/Account/<id>"},"Id":"<id>","Name":"Example"},"objectName":"Account"}
```

Without Name the raw output was

```json
{"record":{"attributes":{"type":"Account","url":"/services/data/v68.0/sobjects/Account/<id>"},"Id":"<id>"},"objectName":"Account"}
```

Serializing the record by itself produced the same nested record. Substituting the literal `'Account'` for the describe name preserved the exact wrapper text. Repeating serialization preserved the text in each execution. Reversing the map entries emitted `objectName` first. Writing `objectName` then `record` with `JSONGenerator` also emitted `objectName` first. The parsed wrappers were equal for each projection. These observations cover these two keys and write sequences.

## Pinned comparison

The default `glade exec --project <project> --debug-log raw` run differed first and only at `record.attributes.url` in the parsed wrapper for **both** projections. It emitted `/services/data/v65.0/sobjects/Account/<id>`. The fixture sets the test org REST context to the observed `68.0` independently of the Apex source API. With that context the anonymous and named replays matched every control, parsed object and raw JSON string. The project receipt lacks the failing substring, its raw output and the corresponding project metadata. These captures do not identify the cause of that assertion.

An exploratory control placed the two SOQL expressions directly inside a list initializer. The pinned checker reported `GLADESEMA025` before serialization. The saved probe uses the reported single-Account assignment for each query. Recapturing this form produced the same 12 native observations.

## Local checks

- `gofmt -w internal/apextest/describe_record_json_native_conformance_test.go` followed by `gofmt -l` on the file produced no outstanding formatting changes.
- `CGO_ENABLED=1 go build -p 2 ./...` passed.
- `CGO_ENABLED=1 go vet -p 2 ./...` passed.
- `CGO_ENABLED=1 go test -p 2 -count=1 -timeout=0 ./internal/apextest -run '^TestDescribeRecordJSONNativeConformance$'` passed on all six API/route combinations and both projections.
- The replay also passed from a clean Git archive. The branch review's pattern scan passed. Its optional private denylist was unset.
- `CGO_ENABLED=1 go test -p 2 -count=1 ./internal/repoguard` reported four personal-provider mailboxes in existing third-party notices and license files. All three files are byte-identical to the pinned tree.

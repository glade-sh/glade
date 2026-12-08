# Response collection member

Salesforce and Glade at `e15f33b0d4587649bac58b319829bd2ef8fb708f` agreed on all 30 observations in `org.tsv`. On both routes the empty control returned an empty list and the subsequent populated case returned both strings in order.

## Native capture

A fresh Developer scratch org used the default settings. The Dev Hub reported the API feature and an empty namespace. The fixture required only its three Apex classes and a test-installed `WebServiceMock`. The Dev Hub confirmed scratch org deletion after the runs.

| Apex class API | Observation time | Named methods passing on exact replay |
| --- | --- | --- |
| 62.0 | 2026-11-30 15:21:02 UTC | 2 of 2 |
| 67.0 | 2026-11-30 15:21:10 UTC | 2 of 2 |
| 68.0 | 2026-11-30 15:21:18 UTC | 2 of 2 |

For each version, all three class metadata files and the project used the listed API. A Tooling API query verified the deployed class versions on replay. The two methods used the same `ProbeResponse` class.

- `CollectionResponseProbe.direct` deserialized each literal in `cases.tsv`.
- `CollectionResponseProbe.boundary` called `CollectionPort.fetch` five times. The mock constructed each response independently and wrote it into the typed response map. The test checked the order of all five mock invocations.
- Both methods observed wrapper presence, member nullness and the serialized list value. Each method completed the empty control before observing the populated case.

The initial capture emitted the five labeled observations together in each method's terminal diagnostic assertion. The included project replays those sequences with exact equality assertions. To repeat, set the project's source API and all three class metadata API versions to the chosen version. From the project directory, run the following against an authorized scratch org.

```sh
sf project deploy start --source-dir force-app --target-org "$SCRATCH_ORG" --api-version "$API_VERSION"
sf apex run test --class-names CollectionResponseProbe --synchronous --result-format json --target-org "$SCRATCH_ORG" --api-version "$API_VERSION"
```

## Pinned Glade comparison

The pinned CLI ran the same replay project separately at each class API. Both methods passed at each version, with the default runtime REST API context of 65.0.

```sh
glade test --project . --class CollectionResponseProbe --test-timeout 0 --no-cache --json
```

With Go 1.27.4 and `CGO_ENABLED=1`, the following checks passed on the pinned tree. The capture added only test data, so the set of changed Go files for `gofmt` was empty.

```sh
go build -p 2 ./...
go vet -p 2 ./...
go test -p 2 -timeout=0 -count=1 -run '^(TestRunSOAPCalloutResponseMapContracts|TestRunJSONDeserializePopulatesCustomGetterAutoSetterListProperty)$' ./internal/apextest
```

The supplemental `scripts/pr-check.sh --repoguard --vet` check against the pinned base failed in `TestPublicReleaseData`. A focused rerun on the base and the capture branch reported the same four findings in third-party notices and licenses. The leak scanner passed its pattern checks and reported that its private denylist was unavailable.

# User.IsActive across factory return and insert

Salesforce and Glade at `e15f33b0d4587649bac58b319829bd2ef8fb708f` agreed on all 12 observations at each of Apex APIs 62.0, 67.0 and 68.0. A blank user's dotted `IsActive` read returned `false` both before the synthetic factory and on its return. Assigning the matching profile preserved the flag. The returned user had a null `ContactId`. An explicit `true` survived the same factory, and an independent control changed from `false` to `true` when the factory assigned the flag.

A separate user received the required insert fields and the running user's internal profile. Its flag read `false` before insert and on the caller immediately after insert. A fresh SOQL query by the inserted ID returned `true`. The comparison covers this synthetic factory and an internal-user insert.

## Capture and replay

The capture ran on 2026-11-30 in a fresh Enterprise scratch org created from `scratch-def.json`, with Communities and Networks enabled. The only deployed metadata was synthetic Apex. Each named test ran with the default isolated test data and its DML rolled back.

The first named-test runs collected the labeled values before any expected values were supplied. A probe-only exception carried the completed debug row in the synchronous result. The replay fixture asserts that full row. `cases.tsv` describes the reads and `org.tsv` records each observed value by class API.

For each API, set the class metadata and project source API to the same version. Deploy the class in `project` to the scratch org and run the named method. The fixture in the tree selects 68.0.

```sh
sf apex run test --target-org "$scratch" --api-version "$api" \
  --tests UserActiveProbe.observe --synchronous --result-format json

glade test --project project --no-cache --class UserActiveProbe \
  --method observe --no-progress --json
```

| Apex API | Salesforce replay, UTC | Salesforce passed / run | Pinned Glade passed / run |
| --- | --- | --- | --- |
| 62.0 | 17:20:07 | 1 / 1 | 1 / 1 |
| 67.0 | 17:20:47 | 1 / 1 | 1 / 1 |
| 68.0 | 17:20:53 | 1 / 1 | 1 / 1 |

The scratch org was deleted after replay. A Dev Hub query returned zero matching active scratch orgs.

With CGO enabled, `go build -p 2 ./...` and `go vet -p 2 ./...` passed. The existing named-runner conformance test also passed with `go test -p 2 -timeout=0 ./internal/apextest -run '^TestStandardCheckboxNewSObjectGetAnonymousIsTestNamedVMNativeConformance$' -count=1`. The fixture adds no Go files to format.

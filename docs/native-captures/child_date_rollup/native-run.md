# Latest qualifying child after update

Captured 2026-11-30 between 13:17 and 13:18 UTC on a fresh Developer scratch org with default settings, no namespace, and no added features. The two synthetic objects use public read/write sharing and a lookup. The scratch administrator had the deployed `ObserveReadyDates` permission set assigned before the recorded runs. It grants create, read and edit access to both objects and read/edit access to the lookup, weight, ready time and observation fields.

Each named test starts from the same `@TestSetup` data. Four children of one parent have weight 1 and ready times at 12:00 UTC on January 1–4, 2024. Insertion order is January 2, 4, 1, 3. The test reads the initial maximum, selects child IDs and weights in descending ready-time order and sets the weight to zero on either the first row or the first two rows in a single DML statement. The after-update trigger saves the filtered maximum to the parent. Back in the test method, the probe reads the saved value, repeats the aggregate, then selects the first qualifying child in descending order.

## Native capture

For each API, set the version in the class metadata, trigger metadata and `sfdx-project.json`. From the fixture project, use the authorized scratch org as the CLI target and run the following commands. Assign the permission set once, after its first deployment.

```sh
sf project deploy start --source-dir force-app --api-version "$api" --wait 10
sf org assign permset --name ObserveReadyDates
sf apex run test --class-names ChildDateRollupTest --synchronous --api-version "$api"
```

The scratch org was deleted after verification. The six [native rows](../../../internal/apextest/testdata/conformance/child_date_rollup/org.tsv) came from the Apex debug log marker `CHILD_DATE_ROW`. The methods first emitted their observations, then ran again with independent datetime assertions against the captured values. Both methods passed at 62.0, 67.0 and 68.0. All three post-update observations were January 3 after clearing one row and January 2 after clearing two.

In the preliminary access control, both API 62.0 methods reached the observations without the grant. At 67.0, both stopped during child setup with a field-access DML exception. The dated rows use the same explicit grant at every version.

## Pinned comparison

Built Glade from `e15f33b0d4587649bac58b319829bd2ef8fb708f` with CGO enabled. For each version, used the same class, trigger, metadata and permission-set assignment (`glade.yml`). The named project test ran both methods with all four date assertions.

```sh
glade test --project . --class ChildDateRollupTest --no-cache --no-serve --no-progress --json
```

Two methods passed at each API, with zero skips. The pinned build matched all six native rows.

## Repository verification

- `go build -p 2 ./...` passed.
- `go vet -p 2 ./...` passed.
- `CGO_ENABLED=1 go test -p 2 ./internal/apextest -run '^(TestNullParentAggregateUpdate|TestRunAggregateExpressionOrderContracts)$' -count=1 -v` passed both selected Go tests.
- The diff contains only probe metadata, Apex, configuration and capture evidence. There were no changed Go files for `gofmt`.

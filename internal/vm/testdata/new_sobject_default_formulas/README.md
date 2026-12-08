# Field default capture

The anonymous Apex probe observes all deployed fields on a fresh custom object with an available record type. The master picklist default is Alpha and the Probe record type default is Beta. Its four routes are the null and explicit record type constructors with `loadDefaults=true`, ordinary Apex construction, and a SOQL read after inserting an object with every custom field omitted. The transaction rolls back its inserted record.

Use an authorized scratch org. From this directory, set `candidate=$(pwd)` and set `target` to the scratch alias. Run the following for each API version in a scratch org with the synthetic object absent. Retain only sanitized component diagnostics and the `DEFAULT_MATRIX` observations.

```sh
api=62.0  # Repeat at 67.0
work=$(mktemp -d)
cp -R "$candidate/mdapi" "$work/mdapi"
sed -i "s#<version>67.0</version>#<version>$api</version>#" "$work/mdapi/package.xml"
(cd "$work/mdapi" && zip -q -r "$work/deploy.zip" .)
sf project deploy start --metadata-dir "$work/deploy.zip" --single-package --target-org "$target" --api-version "$api" --wait 20 --json > "$work/deploy.json"
```

Keep the literal `Enabled__c` checkbox as a deployed control for dot and dynamic access. For each rejected formula field, record the API version, field name, formula, and sanitized Salesforce component error. Remove its `fields` element from the scratch copy and its matching `fieldPermissions` from `DefaultMatrixProbe.permissionset`. If the picklist itself was rejected, also remove the record type's `picklistValues`. Retry deployment until every retained field deploys. The dynamic reads emit a missing-field observation for each omitted field. Preserve rejections alongside the successful rows.

```sh
sf org assign permset --name DefaultMatrixProbe --target-org "$target" --json > "$work/assign.json"
sf apex run --api-version "$api" --target-org "$target" --file "$candidate/probe.apex" --json > "$work/run.json"
jq -er '.result | select(.compiled and .success) | .logs' "$work/run.json" |
    sed -En 's/.*USER_DEBUG.*\|ERROR\|DEFAULT_MATRIX(\||\&#124;)//p'
```

Retain all four observations per deployed field, including nulls, populated-map membership, Apex types, and any route-level exception. Compare the two API versions before converting observations into assertions. For each global reference, `matches` compares to the independently queried value, `matches15` also checks the 15-character ID spelling where applicable, and `literalReference` detects a returned formula string. The picklist row records whether the record actually has the Probe record type. Time-dependent fields report whether their values fall within the measured interval.

Replay the same metadata and Apex locally from the Glade repository root with `go test -v -count=1 ./internal/vm -run '^TestNewSObjectDefaultMatrix$'`. Each API subtest logs the comparison rows. Its assertions cover behavior already captured in Salesforce.

## Global reference oracle

`org.tsv` records the global-reference rows from anonymous Apex and
`@IsTest` at API 62.0 and 67.0. For the test capture, wrap the same
`probe.apex` body in `@IsTest private class DefaultMatrixNativeProbe`
with an `@IsTest static void capture()` method, set the class API version,
and extract the observations from the test log. The two scratch orgs used for
the capture were deleted after both runs.

The Metadata API rejected `Logical__c` at both versions because a Checkbox
default must be `true` or `false`. Its field and permission entry were omitted
from the native deployment. The differential replay uses only the four
global-reference fields in the oracle. It compares each result to the running
user, profile or organization without recording any of those values.

Run the differential replay with
`go test -count=1 ./internal/apextest -run '^TestNewSObjectGlobalDefaultsNativeConformance$'`.

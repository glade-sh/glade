# FlowDefinitionView.Description

A project assertion requiring a nonempty description needs a Flow definition with a known description, queried by that definition’s API name. A label alone supplies no description. Keep the assertion and supply the intended description in the fixture, then verify the definition view returns it.

The two owned Flows here have one active version each. The project contains only Flow metadata. The probe selects one row per API name, checks both labels, and prints each description as JSON so an empty string is distinguishable from null.

| Flow API name | Top-level Flow XML description | Glade at `e15f33b0`, API 62.0 and 67.0 |
| --- | --- | --- |
| ExampleNoDescription | Element absent | `null` |
| ExampleWithDescription | `Owned description control.` | `null` |

To repeat the local observation from the repository root, use the Glade binary built from the revision being checked.

```sh
fixture=docs/native-evidence/flow_definition_description
glade exec --dry-run --project "$fixture" "$(cat "$fixture/probe.apex")"
```

Salesforce documents an optional description on both metadata types and a nullable description on the queried view. Whether deploying the Flow alone supplies the definition description needs a native observation. [Flow metadata](https://developer.salesforce.com/docs/platform/api-metadata/references/meta-types/metadata-flow.html) · [FlowDefinition metadata](https://developer.salesforce.com/docs/platform/api-metadata/references/meta-types/metadata-flowdefinition.html) · [FlowDefinitionView](https://developer.salesforce.com/docs/platform/object-reference/references/standard-objects/object-flowdefinitionview.html)

## Native capture

Use an authorized, clean Developer scratch org with its standard Flow and Apex features. Run as its administrator. Deploy the two active autolaunched Flows at API 62.0 before querying. Use fresh API names as provided here, with no prior versions or separate FlowDefinition metadata. Set `SCRATCH_ALIAS` to the authorized scratch alias and run the following Bash commands from this directory.

```bash
set -eo pipefail
sf project deploy start --target-org "$SCRATCH_ALIAS" --api-version 62.0 \
    --source-dir force-app --wait 10 --json > /dev/null
sf apex run --target-org "$SCRATCH_ALIAS" --api-version 62.0 --file probe.apex |
    sed -nE 's/^.*\|DEBUG\|(Example(No|With)Description=.*)$/\1/p'
```

Record both output lines with the API version. For the API 67.0 comparison, use a fresh scratch org and a copy of the fixture with 67.0 in both Flow files, the project JSON, and both CLI commands. If Salesforce returns the explicit text for the control, that row isolates a Glade projection discrepancy independently of the original assertion. If Salesforce returns null for both, the Flow-only fixture needs definition-level description setup before it can support the nonempty assertion.

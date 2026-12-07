# Loop over a skipped Get Records collection

Captured 2026-11-30 between 15:04 and 15:09 UTC in a fresh, unpackaged Developer Edition scratch org. The running user was the scratch administrator. The project used standard Account and Contact, default org features, and one active, synchronous Account after-save Flow triggered only by updates. No custom fields, permission sets, or other automation were deployed.

At each of 62.0, 67.0, and 68.0, the project, Apex classes, Flow metadata and Salesforce CLI API flag all used the same version. The checked-in project is the 62.0 deployment. Substitute the version in its project and metadata files to replay the other two deployments.

The deployable source, case table, and observations are in the [Flow fixture](../../../internal/apextest/testdata/conformance/flow_skipped_lookup_loop).

## Capture

1. Deploy the project with `sf project deploy start --source-dir force-app --api-version <version>`.
2. For each anonymous row in `cases.tsv`, run `System.debug('OBS|' + <source>);` with `sf apex run --file <file> --api-version <version>` in its own transaction.
3. Run `sf apex run test --tests ContactLoopProbeTest --synchronous --result-format json --api-version <version>`. Each method deliberately returns its observation through an assertion message. The update outcome in `org.tsv` comes from the update inside the probe.
4. Read the four values after `OBS|` in order. They are the number of related Contacts immediately before the update, the DML outcome, the number of loop-body markers, and the number of end-of-loop markers. Each probe uses a fresh Account. All counts are scoped to its Id.

Get Records stores all Contacts where `AccountId = $Record.Id` automatically as `GetContacts`. The loop references that name directly. On the default decision path the Get runs. The bypass path goes directly to the same loop. The one-match bypass control distinguishes a skipped Get from one that silently ran. Iteration and completion create Contacts with distinct last names, after the lookup.

All 24 updates succeeded and reached the no-more-values connector once. Only the executed one-match route entered the loop body. On the pinned Glade build, the executed routes agreed. Both bypass routes faulted with `flow loop EachContact references unknown collection GetContacts`.

## Metadata controls

At each API, validate a separate copy of the Flow using `sf project deploy start --dry-run`. For `undeclared`, change only the collection reference to `AbsentContacts`. For `single_record`, change only `getFirstRecordOnly` to true. Salesforce rejected both definitions. The six deployment diagnostics are in `deploy-controls.tsv`.

The scratch org was deleted after the capture and its removal was verified.

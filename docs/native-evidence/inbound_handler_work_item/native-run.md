# Direct inbound email handler capture

On 2026-11-30 UTC, four named Apex tests called
`ProbeInboundHandler.handleInboundEmail(inbound, envelope)` in a fresh Developer
scratch org. The captures finished at 15:14:47 (68.0), 15:14:56 (67.0), and
15:15:07 (62.0). The CLI request, project source, handler, and test class used
the indicated API version for each deployment.

The org used the default Developer feature set and Task schema. The only
deployed metadata was the two Apex classes and the public hierarchy setting
`InboundRoute__c` with a checkbox (default false) and a text alias.
Each test used isolated data and the same synthetic address.
`@TestSetup` inserted an active User with the running user's profile and a
distinct user ID. The tests exercised the method directly, with no Email
Service configuration, address registration, or mail delivery.

## Reproduction

The fixture and captured rows are in
`internal/apextest/testdata/conformance/inbound_handler_work_item/`.
For each version, set `sourceApiVersion` in `project/sfdx-project.json` and
`apiVersion` in both class metadata files. Run from `project/` against the
disposable scratch org.

```sh
sf project deploy start -d force-app -o "$scratch_alias" --api-version "$api" --wait 10 --json
sf apex run test --tests ProbeInboundRows --synchronous -o "$scratch_alias" --api-version "$api" --json
```

Each test reports its observations through an intentional final
`System.AssertException`. The text between `INBOUND_ROW|` and `|END`
supplies the columns from `scenario` onward in `org.tsv`. A failure before
that assertion supplies no row. All four methods produced a row at each API.

## Observations

- With the org default enabled, the email and alias query selected the seeded
  user. The handler returned true after inserting a Task. A query by the input
  subject returned one Task with the seeded owner.
- With no stored setting, the resolved checkbox was false. With a disabled
  user-level override, the resolved checkbox was also false and the alias was
  inherited. Both skipped the User query (`user_matches=null`), returned false,
  and saved zero Tasks.
- With an enabled setting and an unmatched alias, the User query ran and
  returned zero rows. The handler returned false and saved zero Tasks.
- A fresh `Messaging.InboundEmailResult` had `success=true` in every case.

The pinned runtime at `e15f33b0d4587649bac58b319829bd2ef8fb708f` matched
all 12 native rows. The comparison covers this synthetic query and hierarchy.
Identifying the cause of the legacy handler's false return still requires
its effective setting, exact assignee predicate and match count, and the
return branch or DML outcome for the failing call.

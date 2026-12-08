# Account bulk upsert counts

Salesforce returned two successes and zero failures for each two-record request. The mixed batch updated `seed` and created `fresh`. All three batches stored the same two key/name pairs. The keys present before the call distinguished creates from updates.

## Configuration

Captured on 2026-11-30 UTC. Anonymous runs ended at 10:23 and named tests at 10:24. The Developer Edition scratch definition requested no optional features. The only Account field deployed was `ProbeExternalId__c`, a unique, case-insensitive Text(80) external ID. The running administrator had the `BulkProbeAccess` permission set assigned. Account describe confirmed the type, length, external ID, uniqueness, case sensitivity, and create and update access. The scratch org was deleted after capture.

## Anonymous Apex

Each transaction seeded the keys listed in [cases.tsv](cases.tsv), submitted two new Account instances without record IDs, queried the keys after the upsert, then rolled back. The request order was always `seed=Updated`, then `fresh=New`. Each seeded Account started with `Name='Before'`. Both calls used `Database.upsert(requests, Account.ProbeExternalId__c, false)`.

[org.tsv](org.tsv) records the pre-call count for the two keys, request and result lengths, each result in input order, and every stored key and name in query order. The synthetic service counted successes and failures separately, then classified each success using `isCreated()`. Empty service counter cells identify direct calls.

| Batch | Pre-existing | Successful | Failed | Created | Updated |
| --- | ---: | ---: | ---: | ---: | ---: |
| Mixed | 1 | 2 | 0 | 1 | 1 |
| All-existing | 2 | 2 | 0 | 0 | 2 |
| All-new | 0 | 2 | 0 | 2 | 0 |

## Named Apex tests

`BulkResultFixture68` uses one `@TestSetup` method. It seeds one mixed key and both all-existing keys. The all-new pair has its own prefix. Each method first queries its two keys and checks their membership and original names. The wrapped methods assert each service counter before checking individual results and stored rows. Every method checks the final row count and the key and name of each row.

[named-tests.tsv](named-tests.tsv) records the native and pinned outcomes for each selected method. All six methods passed at each of API 62.0, 67.0 and 68.0.

## Reproduction and pinned comparison

The project contains the API 68.0 metadata and classes. For API 62.0 or 67.0, substitute the corresponding version in the two class names, filenames, references, class metadata and project API version. Use the same version for the anonymous request and test command. The class bodies and Account metadata were otherwise identical.

1. From `project`, deploy `force-app` to a fresh Developer scratch org and assign `BulkProbeAccess`.
2. Run each anonymous script with `sf apex run --api-version <version> --debug-level DEBUGONLY --file <script> --target-org <scratch>`. The two mixed scripts are in `anonymous/`. For the all-existing control, insert a second Account with key `fresh` and name `Before` immediately after the seed insert. For the all-new control, omit the seed insert. Use a fresh transaction per script.
3. Run `sf apex run test --tests BulkResultFixture68 --synchronous --api-version 68.0 --target-org <scratch>` for the named methods. Substitute the version and class suffix for each API.
4. At `e15f33b0d4587649bac58b319829bd2ef8fb708f`, build the CLI with CGO and run `glade exec --project <project> --debug-log raw "<script contents>"` for each input. Run `glade test --project <project> --class BulkResultFixture68 --no-serve --no-cache` for the named tests. The project's `test.permissionSets` setting assigns the same permission set as the native run.

All 117 anonymous debug entries matched the pinned build in order across 18 invocations. In an initial local named-test run that omitted the permission-set assignment, API 67.0 and 68.0 stopped at field access. With the assignment present, all 18 local methods matched Salesforce.

## Remaining observation

The reported service's counter expression and entry point were unavailable. To resolve its zero-count assertion, capture that Apex method or a faithful synthetic equivalent on Salesforce. Record the counter name, initialization and value immediately before the assertion. Use the same two requested keys and log their pre-call presence, per-input results and post-call rows in each batch.

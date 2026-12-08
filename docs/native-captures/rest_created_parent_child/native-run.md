# Parent and child persistence after an Apex REST create

On 2026-12-01, both Apex test methods passed and the two anonymous
transactions committed one linked pair each at 62.0, 67.0 and 68.0.
At each version, the two Apex REST POSTs returned 201. Independent SOQL
reads saw one new linked pair after the first response and both pairs
after the second, with four matching Contacts including the controls.
The scratch org was deleted after the run.

The observations are in [org.tsv](../../../internal/apextest/testdata/conformance/rest_created_parent_child/org.tsv).

## Salesforce capture

Use a fresh Developer Edition scratch org with the checked-in definition,
the scratch administrator, API access, standard Account and Contact, and no
extra features or automation. Run the matrix at Apex 62.0, 67.0 and 68.0.
For each version, set `sourceApiVersion` in the project and `apiVersion` on
both Apex classes to the version under test. Deploy `force-app` from the
project. Start each version with zero matching Accounts and Contacts.

1. Run `ProbeCreateEndpointTest` synchronously. Record each method's result.
   `directHandler` checks the handler's status, selects exactly one parent,
   and counts children linked to its ID. `directDml` exercises the same
   inserts and queries. These observations are inside isolated test methods.
2. Execute `direct-dml.apex` and `direct-handler.apex` as separate anonymous
   Apex transactions. Read the rows from another transaction after each.
3. Send two authenticated POSTs to `/services/apexrest/SyntheticCreate/`
   with content type `application/json`. Use `{"name":"Parent row A"}` and
   then `{"name":"Parent row B"}`. Record each HTTP status.
4. After each POST, run both queries below through the versioned data API in
   separate requests. Match each Contact's AccountId to its parent's Id.
   Record only the parent count and linked child count per name, plus the total
   matching Contacts so an orphan is detectable. Check the first pair again
   after the second POST.

```sql
SELECT Id, Name FROM Account
WHERE Name IN ('DML control', 'Handler control', 'Parent row A', 'Parent row B')

SELECT Id, AccountId FROM Contact WHERE LastName = 'Child row'
```

## Pinned Glade comparison

Tested commit `e15f33b0d4587649bac58b319829bd2ef8fb708f` on Linux/amd64
with Go 1.27.4 and CGO enabled. Each API version used its own project copy
and SQLite database. The following results occurred at all three versions.
Each pair counts matching Accounts and Contacts linked to those Accounts.

| Route | Status | SOQL inside test or via running server | Independent SQLite-backed SOQL |
| --- | --- | --- | --- |
| Direct DML in test | Passed | 1 parent, 1 child | Test transaction |
| Handler in test | Passed, 201 | 1 parent, 1 child | Test transaction |
| Direct DML in anonymous Apex | Succeeded | 1 parent, 1 child via server | 1 parent, 1 child |
| Handler in anonymous Apex | Succeeded, 201 | 1 parent, 1 child via server | 1 parent, 1 child |
| First HTTP POST | 201 | A (1, 1), B (0, 0) | A (0, 0), B (0, 0) |
| Second HTTP POST | 201 | A (1, 1), B (1, 1) | A (0, 0), B (0, 0) |

Both anonymous control pairs remained visible in independent queries during
and after server shutdown. The running server saw four matching Contacts
after the second POST. The independent reader saw only the two controls,
including after a clean shutdown.

Reproduce with the following commands from a versioned copy of the project.
Point `GLADE` at the pinned binary, `DB` at a fresh database, and `PROBE`
at the directory containing the two anonymous Apex files.

```sh
"$GLADE" test --project . --class ProbeCreateEndpointTest --no-serve --no-cache --json
"$GLADE" exec --project . --db "$DB" "$(cat "$PROBE/direct-dml.apex")"
"$GLADE" exec --project . --db "$DB" "$(cat "$PROBE/direct-handler.apex")"
"$GLADE" server --project . --db "$DB" --addr 127.0.0.1:8080
```

From another process, send the two POSTs and SOQL requests above with the
loopback client header `X-Glade-Client: 1`. After each response also run
each query using `glade db query --project . --db "$DB" --json "$SOQL"`.
Repeat the independent reads after stopping the server.

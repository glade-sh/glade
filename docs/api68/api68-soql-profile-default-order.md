# Profile row order without a fixed native rule

Capture paths are relative to `internal/apextest/testdata/conformance/`.

## Finding

Native Salesforce does not return Profile rows in one fixed order for these
two shapes. For rows without ORDER BY, Glade follows the order of current
Developer scratch orgs; for the small LIMIT it keeps its merge-base behavior.

### No ORDER BY

`SELECT Id, Name, UserType FROM Profile WHERE UserType = 'Standard'` returns
the same 18 profiles, with the same permissions, in every captured org. The
order differs by org:

| Capture | APIs | First row |
| --- | --- | --- |
| `profile_default_order_variability/org.tsv:2-20` | 50.0-68.0 | System Administrator |
| `standard_profile_account/org.tsv` | 62.0, 67.0 | Minimum Access - API Only Integrations |
| `standard_profile_account/org.tsv` | the other 17 APIs | Force.com - Free User |

Each capture used one scratch org per run. The order follows the org's
record ids, which Salesforce assigns when it creates the org. Every Developer
scratch org captured from 2026-11-25 to 2026-12-21 (`profile_creation_order`,
the grid org and `standard_profile_scan`) used the order of the first row,
with later custom profiles after the standard ones. Glade returns its seeded
profiles in that order.

### ORDER BY Name with a small LIMIT

`SELECT Name, UserLicense.Name FROM Profile ORDER BY Name LIMIT 1` returned
System Administrator (license Salesforce) in some runs and Analytics Cloud
Integration User in others, at the same API, route and scratch configuration:

- System Administrator: `profile_default_order_variability/org.tsv:21-39`
  (50.0-68.0) and `:41-58` (51.0-68.0), after a full `ORDER BY Name` scan in
  the same transaction; `:60-77` and `:79-96` (51.0-68.0, inside `System.runAs`),
  `profile_order_limit/org.tsv` (62.0, 67.0).
- Analytics Cloud Integration User: `profile_limit_recheck/org.tsv` (62.0,
  67.0, the only query in the transaction, every configuration, three
  repetitions), `profile_default_order_variability/org.tsv:40`, `:59` and
  `:78` (50.0).
- Both at 50.0 in one configuration:
  `standard_profile_inventory/limit-ordering-recheck.tsv:14` and `:20`.

The value follows the org's state, not the source API. In
`profile_limit_org_state/org.tsv` one saved test ran at 50.0 through 68.0 in
three fresh orgs. Each org returned Analytics Cloud Integration User for the
first versions it ran (2, 5 and 7 of them) and System Administrator for every
later one.

In every capture, the full sort, `LIMIT 5` and `ORDER BY Name DESC LIMIT 1`
returned the alphabetical result. Glade returns System Administrator for the
captured administrator window at every version, which matches the grid orgs
and the later rows of each fresh org. Other windows sort the whole match
first.

## Tests

`internal/apextest/profile_default_order_variability_test.go`:

- `TestProfileDefaultOrderNativeVariability` checks that the native rows
  show at least three unordered orders of one profile set.
- `TestProfileNameLimitNativeVariability` checks that both first rows occur
  at 62.0 and 67.0, and that the full sort, `LIMIT 5` and DESC rows are fixed.
- `TestProfileNameLimitFollowsOrgStateNotSourceAPI`, in
  `profile_limit_org_state_test.go`, checks the three fresh orgs and pins
  Glade at every version from 50.0 to 68.0.
- `TestProfileOrderMergeBasePins` pins Glade at 50.0, 62.0 and 68.0. It
  covers typed and dynamic SOQL, a full sort earlier in the transaction, and
  `System.runAs` with and without sharing.

## Open keys

Five grid keys still differ from the grid org at 68.0. All five are order
differences covered above. A fixed rule for either shape would contradict
the other native rows.

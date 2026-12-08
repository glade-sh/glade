# Contact display name after record type selection

A fresh Developer edition scratch org used standard Account and Contact with
two active Contact record types. The Admin profile could use both types and
defaulted to DisplaySelected. Each insert specified its Contact record type.
The project deployed only the metadata under `project/force-app`. The named
test used isolated synthetic records and ran in system mode.

| Apex class and request API | Capture time (UTC) | Named methods executed |
| --- | --- | --- |
| 62.0 | 2026-11-30 16:06:30 | 1 |
| 67.0 | 2026-11-30 16:06:38 | 1 |
| 68.0 | 2026-11-30 16:06:45 | 1 |

For each version, set the class metadata API and project source API to the
table value, then run these commands from the fixture project.

```sh
sf project deploy start --target-org "$scratch" --api-version "$api" --source-dir force-app --wait 8 --json
sf apex run test --target-org "$scratch" --api-version "$api" --tests ContactDisplayTest.observe --synchronous --result-format json --json
```

All three deployments succeeded. Each test reached its final assertion after
checking the selected records and display fields. That assertion transports
the observations as JSON prefixed with `OBS|`, so the named runner reports
one assertion failure (exit 100). The object in each row of `org.tsv` is the
decoded payload. Booleans record Id equality without disclosing record Ids.
The scratch org was deleted after capture.

## Pinned comparison

Built Glade from `e15f33b0d4587649bac58b319829bd2ef8fb708f` and ran
the same class and project metadata at each API.

```sh
glade test --project "$project" --class ContactDisplayTest --method observe --no-cache --no-serve --no-progress --json
```

One method executed at each version. All three JSON objects matched their
native rows. Both selectors returned the seeded Ids. The Contact source name
was Recipient, and both the projected parent name and the final DTO name were
Display Name. The unlinked Contact kept its source name and produced a null DTO
name. On this path, the project mapping owns the choice of display field.

## Dynamic display wrapper

A second Developer edition scratch org ran the extended project with the same
record types. Its wrapper looks up a direct field token and traverses the
relationship when the token is absent. Each version was tested through
`ContactDisplayTest.observe` and through Tooling execute anonymous.

| Apex class and request API | Deployment completed (UTC) | Routes |
| --- | --- | --- |
| 62.0 | 2026-11-30 23:55:12 | isTest, anonymous |
| 67.0 | 2026-11-30 23:55:55 | isTest, anonymous |
| 68.0 | 2026-11-30 23:56:03 | isTest, anonymous |

Use the same deployment and named test commands above. Run the anonymous route
with this command.

```sh
sf apex run --target-org "$scratch" --api-version "$api" --file anonymous.apex --json
```

Both routes found the direct `Name` token and returned Recipient. The dotted
`Account.Name` key returned no token in the Contact field map, so the wrapper
traversed the Account and returned Display Name. The unlinked Contact returned
a null display name. Field-map lookups with a same-object or unknown qualifier
also returned no token. The scratch org was deleted after both routes were
captured at all three versions.

[Captured rows and synthetic project](../../../internal/apextest/testdata/conformance/contact_display_projection)

# Contact as an argument in a dependent class

Salesforce and pinned Glade both rejected the bare name in `new Builder().pick(Contact)` when no local named `Contact` was in scope. Both accepted `new Builder().pick(Contact.SObjectType)`. Adding a String overload preserved those results.

## Named Apex capture

On 2026-11-30 from 14:32:30 to 14:33:28 UTC, a fresh Developer edition scratch org compiled six independent pairs of named Apex classes at each of APIs 62.0, 67.0 and 68.0. The scratch definition used `features: []` and `settings: {}`. The project had an empty namespace and used standard Contact and Account. No records or custom metadata were needed.

For each row in `cases.tsv`, the project contained only the specified `Builder.cls` and `Dependent.cls` under `force-app/main/default/classes`. Both classes had Active status. Their metadata API versions and the project source API version matched the row. Each pair had its own check-only Metadata API deployment.

```sh
sf project deploy start --dry-run --source-dir force-app --test-level NoTestRun \
  --api-version "$api" --target-org "$scratch_alias" --wait 5 --json
```

`org.tsv` records the terminal component results. Each successful deployment compiled both classes. Each rejection had exactly one component failure. After the capture, the scratch org was deleted and a Dev Hub query returned zero matching active scratch orgs.

## Pinned Glade comparison

Built the CLI at `e15f33b0d4587649bac58b319829bd2ef8fb708f` with `CGO_ENABLED=1 go build -p 2 -o glade ./cmd/glade` and ran `glade check --project "$project" --json` on each of the same 18 projects. Every API produced the following results.

| Builder parameter types | Argument in Dependent | Salesforce | Glade |
| --- | --- | --- | --- |
| Schema.SObjectType | Bare Contact | Unknown variable | Unknown variable |
| Schema.SObjectType | Contact.SObjectType | Compiled | Passed |
| Schema.SObjectType | Local Schema.SObjectType Contact initialized to Account.SObjectType | Compiled | Passed |
| Schema.SObjectType and String | Contact.SObjectType, returning Builder | Compiled | Passed |
| Schema.SObjectType and String | Local String Contact, returning String | Compiled | Passed |
| Schema.SObjectType and String | Bare Contact | Unknown variable | Unknown variable |

Salesforce reported `Variable does not exist: Contact` for every rejected pair. Glade exited 1 with one error, `GLADESEMA013`, and the message `method "choose" references unknown variable "Contact"`. Both located the argument in `Dependent.cls` at line 3, column 35. Each accepted Glade project exited 0 with an empty diagnostics list.

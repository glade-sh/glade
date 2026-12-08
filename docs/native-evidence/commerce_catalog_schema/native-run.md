# Commerce catalog types and fields

Salesforce exposed `ProductCatalog`, `ProductCategory`, and `ProductCategoryProduct` in the B2B Commerce fixture at Apex APIs 62.0, 67.0, and 68.0. Named test classes compiled references to all three types and read all 12, 16, and 13 described fields, respectively. In the default fixture, each reference failed compilation with `Invalid type`, and global describe omitted all three objects. The pinned Glade build matched these results on both fixtures.

## Native capture

The capture used two fresh one-day Developer scratch orgs, the scratch administrator, and no additional permission assignments or seeded records. The default fixture used the Developer edition defaults. The B2B fixture enabled `B2BCommerce` and `Communities` with `commerceSettings.commerceEnabled` and `communitiesSettings.enableNetworksEnabled` both true. The bundled configuration establishes availability for that combination. [B2B scratch definition](../../../internal/apextest/testdata/conformance/org_commerce_b2b/shapes/b2b.json)

Salesforce reported the first class deployment starting at 2026-11-30 13:31:34 UTC and the last test deployment completing at 13:34:02 UTC. Each class used its case API in its metadata. Anonymous Apex used the same API via the CLI flag. Both scratch org deletions succeeded, and a subsequent lookup of each deleted fixture returned `NamedOrgNotFoundError`.

[Case inputs](cases.tsv) and [native rows](org.tsv) include the positive `Account` control and a synthetic missing custom object. Field lists contain the sorted keys from the Apex describe map. The `Account` field-read control used only `Name`. For the missing custom object, the static probe covered the type declaration.

1. Deploy a public `CatalogDescribe<api>` class for each API using `sf project deploy start`. Its static `observe()` method contains the [global describe probe](global-describe.apex). Use `sf apex run --api-version <version> --file <file>` for the method call and for the standalone probe. The two routes returned the same rows.
2. Substitute each object for `T` in the type and field cases. For each Commerce object, substitute its B2B field keys at that API, in the recorded order, for `F1` through `Fn` on **both** fixtures. Wrap each case in its own `@IsTest static void availability()` method in a separate `@IsTest` class. Use `sf project deploy start --dry-run` and read the component result for each class. The table records the primary type error when Salesforce also emitted cascading diagnostics.
3. Run the classes that compiled plus one named describe assertion method per API with `sf project deploy start --dry-run --test-level RunSpecifiedTests --tests <names>`. Salesforce ran and passed all 9 selected methods on default and all 27 on B2B.

## Pinned comparison

Built Glade from `e15f33b0d4587649bac58b319829bd2ef8fb708f` with CGO enabled. Each local fixture included its corresponding `config/project-scratch-def.json`. The local probes used the same class source, class metadata versions, anonymous source, and named test selections.

| Command | Pinned result |
| --- | --- |
| `glade exec --project <fixture> --debug-log <log> <source>` | Matched every global-describe membership and every field key in the 12 native runs across both shapes, three APIs and two routes. |
| `glade check --project <fixture> --no-cache --format json` | Matched every Commerce type and field-read compilation outcome. The default fixture rejected all six Commerce classes per API. The B2B fixture accepted all six. Both accepted the Account controls. |
| `glade test --project <fixture> --class-file <selection> --json` | Default passed 9 of 9. B2B passed 27 of 27. |

One control differed. Salesforce rejected the static declaration of `MissingCatalogProbe__c` on both fixtures at all three APIs. Glade produced no checker diagnostic for that declaration. Both systems omitted the invented custom object from global describe. This difference concerns an undeclared custom object. The three standard Commerce types matched on every measured route.

## Local verification

The build, vet, and focused tests passed with `CGO_ENABLED=1`. The capture changed four evidence files and no Go files.

```sh
go build -p 2 ./...
go vet -p 2 ./...
go test -p 2 ./internal/storage -run '^(TestOrgCommerceB2BCapturedFamily|TestOrgCommerceFamilyAvailabilityCaptured)$' -count=1
go test -p 2 -timeout=0 ./internal/apextest -run '^(TestStandardObjectShapeCompileGateScope|TestOrgB2BAndCommunityAvailabilityProjectRoutes)$' -count=1
```

`go test -p 2 ./internal/repoguard -count=1` reported four personal-mailbox findings in existing third-party notice and license files. Running `go test -p 2 ./internal/repoguard -run '^TestPublicReleaseData$' -count=1` on a clean checkout of the pinned commit reproduced all four findings at the same locations.

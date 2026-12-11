# Root Site and SiteDetail replay

A root Visualforce site has a null `UrlPathPrefix`. Query its `SiteDetail` by
binding the site's ID to `DurableId`. Salesforce returns the detail key as
15-character text and accepts either the 15- or 18-character ID as a filter.
[CustomSite](https://developer.salesforce.com/docs/platform/api-metadata/references/meta-types/metadata-customsite.html) · [SiteDetail](https://developer.salesforce.com/docs/platform/object-reference/references/standard-objects/object-sitedetail.html)

## Local replay

Run from the repository root.

```sh
CGO_ENABLED=1 go test -p 1 -count=1 -run '^TestSiteDetail(OrgFixture|ProjectMetadata|ProjectNativeConformance)$' ./internal/apextest
```

The pre-deployment replay loads the scratch definition and Apex classes. It
checks the empty list, singleton exception, and required SiteDetail filter
before deploying a page or a Site. The configured control imports
`configured.json` into a fresh copy of that project org. The deployed-project
control loads the inactive CustomSite and its Visualforce page. The native
replay checks each marker from the root and prefixed deployments in execute
anonymous and in an Apex test at APIs 62.0 and 67.0.

```sh
fixture=internal/apextest/testdata/site_detail_org
go run ./cmd/glade test --project "$fixture" --no-serve --no-cache --class RootSiteProbe --method configuredSiteDetail
go run ./cmd/glade test --project "$fixture" --no-serve --no-cache --class RootSiteProbe --method deployedSiteVisible
```

Each command selects one Apex method. Before the SiteDetail read projection,
the native replay found no detail for the deployed root Site, and an unfiltered
SiteDetail count completed in the empty project.

## Native capture

Use a fresh Developer scratch org with the included Sites feature definition.
Run from the fixture directory with the authorized scratch org selected. Store
CLI output in private logs and keep only identifier-free observations.
[Native observations](native/org.tsv)

```sh
src=force-app/main/default
sf project deploy start --source-dir "$src/classes" --wait 10 > deploy-classes.log 2>&1
sf apex run test --tests RootSiteProbe.emptySiteOrg --synchronous --result-format json > empty.json 2>&1
sf project deploy start --source-dir "$src/pages" --source-dir "$src/sites" --wait 10 > deploy-site.log 2>&1
sf apex run test --tests RootSiteProbe.configuredSiteDetail --tests RootSiteProbe.deployedSiteVisible --synchronous --result-format json > configured.json.log 2>&1
```

At API 67.0, the original empty control failed on the unfiltered
`SiteDetail` count with a required `DurableId` filter. The corrected empty
control passed before deployment. Both configured tests passed after deployment
with the 15-character `DurableId` assertion. With the root site deployed,
`native/filter.apex` captured the same restriction for a count, a row query,
a filter on `SecureUrl` alone, and negative `DurableId` predicates.
An equality or membership predicate on `DurableId` exposed the row, including
when used with a second predicate or in each side of an OR. Both execute
anonymous and `@IsTest(SeeAllData=true)` observed the same results at APIs 62.0
and 67.0.

For the TSV capture, run `native/root.apex` after deploying the root site.
Then deploy `native/SyntheticPrefixed.site-meta.xml` from the project's
`sites` directory and run `native/keys.apex` and `native/prefixed.apex`.
Run each script via execute anonymous and as the body of an
`@IsTest(SeeAllData=true)` method at APIs 62.0 and 67.0. The capture used an
intentional assertion to transport the same marker strings that the replay
scripts emit via debug. The scratch org was deleted after capture.

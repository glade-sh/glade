# Loaded read-only defaults on return order inserts

Capture paths are relative to `internal/apextest/testdata/conformance/`.
`R` means `return_order_loaded_defaults/org.tsv`. Line numbers count the
header.

## Rule

An insert fails with `CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY` when all of these
hold:

1. The org is the captured plain Developer shape (edition Developer, no
   features), and the code runs in a saved `@IsTest` class outside a trigger
   and async work. The class API is 50.0 through 68.0.
2. The record was built with `newSObject(null, true)` in that test or in a
   class it called, and no code assigned the field below.
3. The record is one of:
   - `ReturnOrder`, loaded `StatusCategory = Activated`;
   - `ProductItem`, loaded `IsProduct2Serialized = false`;
   - `ProductServiceCampaignItem`, loaded `StatusCategory = None` (the type
     exists from API 51).
4. The class that runs the DML is at API 67.0 or 68.0 and uses the default
   access mode. The API that loaded the record does not matter. For
   `ReturnOrder` only, an explicit `AccessLevel.USER_MODE` call is also
   denied at every API 50.0 through 68.0.

The message is `Operation failed due to fields being inaccessible on Sobject
<Object>, check errors on Exception or Result!  fieldNames: <Field>` and the
field list is `<Field>`. The denial comes before required-field and
field-integrity validation.

For `ReturnOrder`, condition 1 also holds in a `System.runAs` block for the
test user and in a `SeeAllData=true` test.

- NATIVE return-order-loaded-denied R:5 istest 67.0
- NATIVE return-order-loaded-denied R:6 istest 68.0
- NATIVE return-order-loaded-denied-seealldata R:8 istest 67.0
- NATIVE return-order-loaded-denied-seealldata R:9 istest 68.0
- NATIVE return-order-loaded-saved R:13 istest 50.0
- NATIVE return-order-loaded-saved R:14 istest 55.0
- NATIVE return-order-loaded-saved R:3 istest 60.0
- NATIVE return-order-loaded-saved R:4 istest 66.0
- NATIVE return-order-loaded-saved-seealldata R:7 istest 66.0
- NATIVE return-order-loaded-anonymous-saved R:10 anonymous 66.0
- NATIVE return-order-loaded-anonymous-saved R:11 anonymous 67.0
- NATIVE return-order-loaded-anonymous-saved R:12 anonymous 68.0
- NATIVE return-order-user-mode-denied R:3,4,5,6,13,14 istest 50.0-68.0

Each `RtoLoadedInsert` row covers these methods: one row, two rows, null
`AccountId`, omitted `AccountId`, `Database.insert(row, false)`, a typed cast,
plain construction, same-user `runAs`, a `with sharing` and a
`without sharing` saver, explicit `USER_MODE`, and the `ProductItem` and
`ProductServiceCampaignItem` loaded and plain inserts.

`W` means `return_order_loaded_widening/org.tsv`. Its rows settle the
widening axes at 50.0, 60.0, 66.0, 67.0 and 68.0. For `ReturnOrder`
(lines 2-11) every cell agrees with Glade:

- Relay chain. The API of the class that runs the DML decides condition 4.
  The API that loaded the record does not. A 50.0 test that hands the record
  to a 67.0 saver is denied. A 67.0 test that inserts a record a 60.0 class
  loaded is denied.
- Same-user `runAs` and `SeeAllData=true`. A record loaded there carries
  `StatusCategory = Activated`, and `USER_MODE` denies its insert at every
  API.
- Row count. Three loaded rows, and a list that mixes loaded and plain rows
  in either order, fail whole at 67.0 and 68.0. `Database.insert(rows, false)`
  fails only the loaded row. All of them save at 50.0 through 66.0.

- NATIVE return-order-loaded-relay-rows W:2-6 istest 50.0-68.0
- NATIVE return-order-loaded-seealldata W:7-11 istest 50.0-68.0

For `ProductItem` and `ProductServiceCampaignItem` (lines 12-16) the rows
show the same DML-API rule. A record loaded at 60.0 or 66.0 is denied when a
67.0 or 68.0 class inserts it. A record a 50.0-66.0 test loads is denied by a
67.0 or 68.0 saver. Three loaded rows fail whole, and a partial insert fails
only the loaded row. The first draft also required the load API to be 67.0 or
68.0. That contradicted these rows and is fixed.

- NATIVE catalog-loaded-dml-api W:12-16 istest 50.0-68.0

## Where it applies

The table is `standardInsertDefaults` in
`internal/vm/standard_insert_defaults.go`. `loadStandardInsertDefaults` marks
the loaded value. `userModeDMLRecordAccessForScope` checks it.

- `catalogSuppliedInsertDefaults` marks a value the catalog already loaded.
  These objects record no configured-field snapshot. Loaded at API 67.0 or
  68.0, the value gets the ordinary captured mark. Loaded below 67.0, it gets
  `capturedCatalogInsert`: its DML write stays as before, and
  `catalogInsertDefaultDenied` denies it only in a default-mode insert by an
  API 67.0 or 68.0 class.
- `loadedInsertDefaultRoutes` adds the test-user `runAs` and `SeeAllData`
  routes. Today it holds only `ReturnOrder`.

## Left at merge-base behavior

The rows show these differences. They fall outside this rule and stay as
they were:

- The loaded default map. Native `ReturnOrder` also loads `IsDeleted`,
  `ShipmentType` and `Status`. Native `ReturnOrderLineItem` loads seven more
  fields. Glade adds `CurrencyIsoCode` to `ProductItem` and
  `ProductServiceCampaignItem`. Anonymous Apex loads no `StatusCategory`.
- An empty loaded `ProductItem` at APIs 50-66: native reports
  `INSUFFICIENT_ACCESS_ON_CROSS_REFERENCE_ENTITY`, Glade reports
  `REQUIRED_FIELD_MISSING`.
- A loaded `ReturnOrderLineItem` with no product: native reports
  `FIELD_INTEGRITY_EXCEPTION` on `Product2Id`, Glade saves it.
- A second `ProductItem` for the same product and location: native reports
  `DUPLICATE_VALUE` on `Product2Id` (`W` lines 12-16), Glade saves it.

There are no rows for these routes, so they keep merge-base behavior:
triggers, flows, async work, `runAs` for another user, other editions,
`ProductItem` and `ProductServiceCampaignItem` under `runAs`, `SeeAllData`
or explicit `USER_MODE` below API 67, and a `ProductItem` or
`ProductServiceCampaignItem` loaded below API 67 and then inserted under
explicit `USER_MODE`.

## Tests

- `TestReturnOrderLoadedDefaultsNativeConformance` (`internal/apextest`)
  replays rows 3-14 through the test runner and anonymous Apex. It pins the
  merge-base cells listed above.
- `TestReturnOrderLoadedDefaultsUncapturedRoutes` (`internal/apextest`) pins
  the trigger, other-user `runAs` and Enterprise routes.
- `TestReturnOrderLoadedDefaultsWideningNativeConformance`
  (`internal/apextest`) replays `W` rows 2-16, with the relay classes copied
  per API as the capture ran them. In lines 12-16 it maps only the
  `ProductItem` `DUPLICATE_VALUE` cells to the merge-base Glade result.

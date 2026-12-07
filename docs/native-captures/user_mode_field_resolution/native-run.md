# Native SOQL field resolution captures

The [capture table](../../../internal/apextest/testdata/conformance/g3fix_ledger/g3fix-023-native.tsv) contains one JSON observation for each of ten named Apex tests at every integer source API from 50.0 through 68.0. Each test reached its query and emitted its intentional assertion. Each method returned the same normalized payload at all 19 versions.

On 2026-12-02 from 02:23 through 02:25 UTC, a fresh, non-namespaced Developer Edition scratch org supplied 166 observations. The eight shape methods at 62.0, 67.0 and 68.0 reuse the 24 corresponding rows in [the original native fixture](../../../internal/apextest/testdata/conformance/user_mode_inaccessible_shapes/org.tsv). Both join methods were captured at all 19 versions to retain their full exception messages.

The deployment combined the objects and permission sets from the [shape fixture](../../../internal/apextest/testdata/conformance/user_mode_inaccessible_shapes/project) and [Q4 restricted fixture](../../../internal/apextest/testdata/conformance/c11_q345/project/c11-q4-fresh-api62-restricted-admin-c1). It included complete copies of the three named fixture classes. Each copy had a version suffix added to its class declaration and filename, and its ApexClass metadata specified the source API under test. The combined metadata package deployed at 68.0. The capture table uses the original class names. The join payload retains the API string literal that its source class emits.

For each class and version, the runner used the following command with one test selector for each requested method. Any test request rejected because Salesforce had another synchronous operation in progress was rerun serially.

```sh
sf apex run test --target-org "$scratch" --synchronous --api-version "$version" \
  --tests "$class.$method" --result-format json --json
```

The table stores the full JSON object from the deliberate capture assertion with sorted keys. In join observations the org, actor and profile identity fields had their expected ID prefixes and lengths checked before replacement with the existing fixture value `<ID:REDACTED>`. Both join methods emitted a query-stage exception. Both the dynamic and static arms of all eight shape methods emitted a query exception.

The capture runner deleted its scratch org and verified that the owning Dev Hub returned zero matching active scratch org records.

## Local comparison

The local comparison used the same fixture classes and selected methods. For each source API, a temporary project copy set `sourceApiVersion` and each class's `apiVersion` to the version under test. The CLI ran `glade test --project "$project" --class "$class" --filter "$methods" --parallelism 1 --no-cache --no-progress --json`. Each selection included the class's passing baseline test. The comparison decoded the capture assertion as JSON and normalized the three join identity fields.

At commit `481bd978734143cf23a5b74ae4d25d65e2d151eb`, all ten probes differed at each API from 50.0 through 61.0. All ten matched at each API from 62.0 through 68.0. After the USER_MODE field-access change, all 190 captures matched.

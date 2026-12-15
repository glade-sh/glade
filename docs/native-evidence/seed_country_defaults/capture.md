# Default scratch country

The three saved Apex tests returned the same complete native outcome at every API from 50.0 through 68.0. `internal/apextest/testdata/conformance/seed_country_defaults/native.json` records that outcome, including the escaped pipe in the Salesforce log. All three scratch definitions requested Developer edition, EnableSetPasswordInApi and Lightning Experience, and omitted country.

These are the historical capture locations at commit `07c3e815b317e6a8d85478e765361631a2eb43f9`. Each range has one row per API in ascending order.

| Probe | Capture | Lines |
| --- | --- | --- |
| anonfixture-11b8e8b0022cfc162ed622a0 | grid-retriage-int6/chunks/chunk-11.jsonl | 20–38 |
| anonfixture-5ee29e15927a46fc49295c1a | grid-retriage-int6/chunks/chunk-10.jsonl | 134–152 |
| anonfixture-60a5732b5b41e46ac1137990 | grid-retriage-int6/chunks/chunk-01.jsonl | 153–171 |

The regression uses the repository's CountryLocaleProbe to reproduce the complete observation in a saved Apex test. It also checks a fresh user with no country and an explicitly assigned country.

All 57 original saved-test payloads matched after applying the country default during Developer scratch-project initialization. The baseline differed in Organization.Country and User.Country in all 57. Per-version field observations and archive row numbers are in `internal/project/testdata/default_scratch_country/org.tsv:2`.

Seeding US in storage for every local org made the existing `TestRunExecScratchCountryUser/none` and `/unlisted` assertions fail. Applying the default to Developer scratch definitions that omit the country preserves both cases. An explicit German definition also retained its captured country and locale.

# Permission set assignment expiry

At each API from 50.0 through 68.0, the replay staged the two captured versions of the `r6flow_expiry` project. Each contains `R6ExpiryTest.future`, `past` and `revoked`. Every source and metadata file matched the corresponding archived bytes. Salesforce and Glade both rejected both deployments at 50.0–51.0 for `ExpirationDate`, and at 52.0–56.0 for `IsRevoked`. The component, file, line, column, diagnostic text and multiplicity matched for all 42 receipts. Rows for the assigned API interval are in `internal/apextest/testdata/conformance/g3fix_ledger/g3fix-095-replay.tsv`.

Glade accepted both deployments at 57.0–68.0. The two published capture ledgers and the grid chunks contained 38 native method controls for these versions. Glade matched all 38, including the complete method outcome for each of the three selectors in one project at every accepted API. The other project's revoked selector has two native grid controls, at 67.0 and 68.0. The capture locations and outcome hashes are in `internal/apextest/testdata/conformance/g3fix_ledger/g3fix-095-method-controls.tsv`.

The supplied U0245 key identifies five of the 15 assigned probe/version pairs. The capture archive identifies six selectors across these two projects. It does not identify the other two selectors assigned to U0245. The ten pairs for those two probes remain open until the fold27 keys establish their identities.

Across all twelve archive chunks, six selectors recorded the single `IsRevoked` diagnostic on `R6ExpiryTest` at line 7, column 39 in each of APIs 52.0–56.0. Two selectors share the assigned probe's complete native deployment receipt at all five versions, including the capture timestamp. The other three selectors have the same component diagnostic at each version and different capture timestamps. The table locates the native outcomes under `grid-retriage-int6/chunks/` at `5c5dde830e4d1d12ff5f9bb42af1484f826b1e01`. Only the first selector has a supplied fold27 key.

| Selector | Chunk | Lines for API 52.0–56.0 | Complete receipts equal to the supplied probe |
| --- | --- | --- | ---: |
| `remaining-27255111dc636583611d9148` | 07 | 3646–3650 | 5 |
| `remaining-4ac763aeff67ce049b2fe4e5` | 05 | 3911–3915 | 5 |
| `remaining-f6ad98a02bc28bb1bd9dec74` | 04 | 5040–5044 | 5 |
| `remaining-3962fb408a4ac56eda9f2cc4` | 08 | 3743–3747 | 0 |
| `remaining-5e5f858ef770f951dcd7785c` | 03 | 4054–4058 | 0 |
| `remaining-9e42f672f24d7b87aa780ec9` | 01 | 4445–4449 | 0 |

The supplied selector stages the API 67 flow. All five archived source and metadata files match the files in `internal/apextest/testdata/conformance/r6flow_expiry/api67` byte for byte. At API 67.0 the repository's own saved-test captures cover all three methods on that project (`internal/apextest/testdata/conformance/r6flow_expiry/org.tsv:11–13`). Replaying the archived project produced `true|MATCH` for `future`, `false|PASS` for `past`, and the captured inaccessible-field setup error for `revoked`. The absolute end of each assertion message matched, including the punctuation on the setup error. This supplies an accepted-version control for the assigned `future` selector.

The fold27 U0327 ledger records the table's first three selectors at APIs 50.0 and 51.0 (`ee0905a16e2957890eb3439161624269e4cb6faa:internal/apextest/testdata/conformance/g3fix_ledger/g3fix-094-deployment-replay.tsv:2–7`). Replaying all three selectors on this branch matched the four component diagnostics in each of those six receipts. At APIs 52.0–56.0 each selector matched the single native diagnostic in all five receipts. This confirms the same three selectors across the deployment boundary as fixture controls. The U0327 ledger covers only APIs 50.0 and 51.0, so the two additional U0245 assignments remain open.

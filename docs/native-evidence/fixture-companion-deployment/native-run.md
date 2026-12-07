# Fixture companion deployment

The native observations are from commit `5c5dde830e4d1d12ff5f9bb42af1484f826b1e01`. Each range below identifies consecutive per-version rows in `grid-retriage-int6/chunks/`. The `diagnostics.tsv` file groups versions only when every native component, filename, message, line and column agrees, including repeated and dependent-class diagnostics.

The local replay started at `481bd978734143cf23a5b74ae4d25d65e2d151eb`. It staged the linked repository files, reconstructed the three test methods from their anonymous Apex fixtures, and checked the Git blob identity of every staged source against the capture manifest. Both the project and each Apex class sidecar used the source API under test. Non-class metadata retained its captured bytes. The local commands were `glade check --json --no-cache` and `glade test --class <entry> --json --no-cache --no-serve`.

## U0151

The subscriber fixture requires an installed package. The default scratch definition cannot create the namespaced custom object or field. Both dependent classes report the root failure at line 3, column 20. See `internal/apextest/testdata/conformance/standard_parent_routes/managed/installed-field.json`.

Native rows are in `chunk-05.jsonl`, lines 96–114.

## U0168

The staged overlay contains a sharing rule and a class referencing PrivateProbe__c. It omits the private object. The working fixture layers the overlay on no_rows_visibility/project in `internal/apextest/no_rows_same_group_test.go`. Both the Apex class and the sharing rule failed native deployment.

Native rows are in `chunk-05.jsonl`, lines 1380–1398.

## U0170

The selected method inserts an Account. The staged project also deploys BusinessLicenseApplication.RT, R5RtProbe and the RTP permission set in a default scratch definition. The original successful fixture uses PublicSectorAccess, as documented in `docs/native-evidence/standard_recordtype_picklist_default/native-run.md`.

Native rows are in `chunk-00.jsonl`, lines 1401–1419.

## U0344

All 14 errors belong to the four companion classes NullCore62, NullCore67, NullProbe62_00 and NullProbe67_00. The selected method wraps start.apex, which starts a flow and references none of those classes.

Native rows are in `chunk-06.jsonl`, lines 305–307.

## U0375

The two errors belong to NullProbe62_00 and NullProbe67_00 at line 1, column 295. The selected method has zero compiler errors.

Native rows are in `chunk-06.jsonl`, line 308.

## Local component comparison

| Cluster | Source versions | Native errors per deployment | Glade check errors | Exact component matches | Glade test method |
| --- | --- | ---: | ---: | ---: | --- |
| U0151 | 50.0–68.0 | 16 | 0 | 0 | Passed |
| U0168 | 50.0–68.0 | 8 | 0 | 0 | Ran and failed |
| U0170 | 50.0–68.0 | 13 | 6 | 0 | Passed |
| U0344 | 50.0–52.0 | 14 | 0 | 0 | Ran and failed |
| U0375 | 53.0 | 2 | 0 | 0 | Ran and failed |

Glade staged the object, field, record type, sharing rule, permission set and flow files present in the capture manifests. The repository replay copies these non-class sources in `advisor/oracle/fold11-deployment/replay_deploy_keys.py`, lines 105–115. Its component comparison at lines 169–171 returns no comparison for an unmapped metadata kind.

## Orchestration acceptance controls

At APIs 54.0–68.0 Salesforce deployed this package and the entry method logged STARTED (chunk-06.jsonl, lines 309–323). Glade accepted the classes. Its execution of the active Orchestrator flow raised System.TypeException at createInterview. The staged flow file is present. This is a separate runtime difference from the companion compilation failures at APIs 50.0–53.0.

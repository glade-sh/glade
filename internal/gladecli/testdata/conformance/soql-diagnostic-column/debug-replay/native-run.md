# Saved Apex test with a five-level child query

Salesforce captured `sweep-0049b390f45a6d91` at each source API from 50.0 through 68.0. The debug-channel observations are in `5c5dde830e4d1d12ff5f9bb42af1484f826b1e01:grid-retriage-int6/chunks/chunk-09.jsonl`, lines 5105–5123. The assertion-channel fixture in the parent directory independently covers all 19 versions in `org.tsv`, lines 2–20.

At APIs 50.0–60.0 the deployment of the selected test class produced one ApexClass component failure for `classes/OracleSweepTest.cls`. Salesforce reported the opening bracket at line 3, column 24 and the problem “SOQL statements cannot query aggregate relationships more than 1 level away from the root entity object.” The failure carries the component name, Error severity, false success and lifecycle flags, and the time of the individual deployment. At APIs 61.0–68.0 the method passed and logged `ORACLE&#124;DEPTH_OK levels=5`.

The adjacent synthetic class uses the same relationship depth and bracket position. Run `OracleSweepTest.probe` in an empty project, setting both the project and class metadata to each API in turn. With `glade test --json`, the baseline at `481bd97873` reports line 3 in `data.excludedClasses[0]` and omits its column at all eleven rejecting versions. Its text diagnostic includes both coordinates.

The gate adapter at `15b4c2b3eca0581c5da29bd6079111c774783ff2:grid-retriage-int6/tools/oracle-glade.py`, lines 130–134, reads only `tests[].problem.message` on compile failure. It creates an array of strings and adds `phase`. The Salesforce capture contains an array of deployment error objects. HARNESS identifies this replay discrepancy. Salesforce rejected the selected class itself.

The candidate reported the native class, file, line, column and full problem for all 11 rejections. Both local fixtures reproduced their respective method outcomes at every API from 61.0 through 68.0. With the unmodified gate adapter and comparator, the debug replay returned 11 different and 8 equal. The original deployment timestamps occur only in the Salesforce rows.

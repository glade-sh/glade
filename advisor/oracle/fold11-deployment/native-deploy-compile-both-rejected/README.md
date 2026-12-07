# Saved Account child relationship deployment errors

| Comparison against Salesforce | Keys compared | Fixed | Still open |
| --- | ---: | ---: | ---: |
| Component type, name, file, full problem text, line, column and multiplicity | 2 | 2 | 0 |
| Entire deployment payload, strict oracle diff | 2 | 0 | 2 |

At APIs 51.0 and 52.0, Salesforce rejected both Account child queries in the saved Public Sector class. The following four failures appeared in each deployment. For the two dependent classes, Salesforce repeated the first query excerpt inside the recompilation message.

| Class | Failure | Apex line | Apex column | Query row | Query column |
| --- | --- | ---: | ---: | ---: | ---: |
| IndustriesProbe | Unknown ApplicationForms relationship | 5 | 39 | 1 | 28 |
| IndustriesProbe | Unknown AccountApplicants relationship | 26 | 39 | 1 | 28 |
| IndustriesProbeTest | Depends on IndustriesProbe | 5 | 39 | 1 | 28 |
| VersionProbe375d4e1a2f43 | Depends on IndustriesProbe | 5 | 39 | 1 | 28 |

The pinned baseline at `3c74e07a3c6989cfce82093fc70da502ece953a5` returned a single compile-error string. The group base at `bebb0eedc48f48fe6b771a2128ff8d253d645ce6` attributed all four failures, but pointed to Apex column 67 and reported query column 29 in a single-line excerpt. The focused regression failed at both APIs on both revisions. The candidate points to the opening bracket and preserves the Salesforce multiline excerpts, including the caret and both dependent messages.

Salesforce records the component lifecycle flags and deployment timestamp in each error. Glade emits its CLI diagnostic fields. The original strict comparator reports both payloads different on all three revisions. The native receipts end at deployment, before a test method ran.

## API boundaries

Chunk 00 records six component failures at API 50.0, the same four at every API from 51.0 through 58.0, and a method outcome at 59.0. Separate boundary replays verified all six components at 50.0, all four at 58.0 and the same Glade method outcome as the group base at 59.0. The strict method comparison at 59.0 remains different. These three control keys are outside the two assigned keys.

## Evidence and reproduction

The assigned probe is `anonfixture-5f4306945de0d9d5d2740e71`. The replay uses the packaged sources and scratch definition in `../replay-fixtures`. The five selected observations from chunk 00 are in `native.jsonl` and `controls.jsonl`. The indexed observations came from lines 154 and 155 of the original chunk. The index in `keys.tsv` gives the SHA-256 of each complete native outcome. The bound captures are in `baseline.jsonl`, `group-tip.jsonl` and `candidate.jsonl`.

Run from the candidate repository root. The replay stages the captured classes and runs the deployment check once for each API version in the key index. It writes `glade.jsonl` and `diff.jsonl`. The verifier uses the indexed native outcomes in `native.jsonl`.

```sh
e=advisor/oracle/fold11-deployment/native-deploy-compile-both-rejected
python3 advisor/oracle/fold11-deployment/tools/build-oracle-glade.py . --out /tmp/grid-f11-r2-check
python3 advisor/oracle/fold11-deployment/replay_deploy_keys.py "$e/keys.tsv" --binary /tmp/grid-f11-r2-check --out /tmp/grid-f11-r2-check-replay
python3 advisor/oracle/fold11-deployment/verify_deploy_receipts.py "$e" --capture /tmp/grid-f11-r2-check-replay/glade.jsonl
(cd advisor/oracle/fold11-deployment && GLADE_ORACLE_BINARY=/tmp/grid-f11-r2-check python3 -m unittest test_deployment_gate.DeploymentOverlayTest)
```

To verify the historical baseline and candidate captures, run the receipt verifier with the evidence directory alone.

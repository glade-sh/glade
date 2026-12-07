# native-deploy-dependency-both-rejected

Compared 44 exact probe/API pairs from baseline `3c74e07a3c6989cfce82093fc70da502ece953a5`. **44 deployment findings fixed, 0 open.** For each fixed key the candidate rejects the staged fixture before test execution and matches every native component type, full name, filename, error message, line and column, including repeated errors and dependent classes.

The unmodified `oracle-diff.py` comparison reports **0 equal and 44 different** at baseline and candidate. Salesforce records deployment timestamps and lifecycle fields in a different envelope from Glade's diagnostics. The deployment counts above measure component failures only. The original native receipts and the strict comparison remain available for every key. None of these native receipts contains a method outcome.

| Native finding | Keys | Candidate deployment |
| --- | ---: | --- |
| Industries relationship and type errors at API 50 | 1 | All four primary failures and both dependent class receipts match. |
| FlowInterview.InterviewStatus at API 50 | 2 | The excerpt, caret, Apex location and dependent class failures match. |
| WebStore.OptionsCartCalculateEnabled at APIs 56–58 | 9 | Each report locates the invalid constructor. |
| WebCartAdjustmentBasis at APIs 50–53 | 4 | Both the type declaration and DML statement fail at their respective locations. |
| AuthProvider direct field access at APIs 50–63 | 28 | All 24 staged component failures per key identify the rejected field token. |

The baseline already rejected these fixtures but its test output combined or removed component attribution. The candidate retains separate occurrences even when their problem text is identical.

## Fixture and capture evidence

- `keys.tsv` indexes the original `grid-retriage-int6/chunks/chunk-NN.jsonl` by probe and version. Its native digest covers the entire unchanged outcome serialized as compact, sorted-key JSON. The staged digest covers the sorted map of relative metadata paths to file SHA-256 values. Its shape digest covers the resolved scratch definition.
- `fixtures.json` lists the entry, declaring classes, non-class metadata, scratch definition, and original manifest chunk for each probe. Sidecars stage every Apex class at the row API for these keys. Dependency files retain their authored contents except versioned page or trigger sidecars.
- I reconstructed the isolated native deployment using the campaign fast runner at `9b8c34218e8e28180881aa2ab08db2760a35507e`, stopping at the Salesforce transport boundary. Every staged class, sidecar and metadata file matched the local payload byte for byte. The native runner uses Metadata API 68.0 for transport. For plain class-only fixtures the first bulk path admits partial success and checks saved class versions. I verified the same individual class bodies and API versions in its Metadata API payload. Failed units fall back to isolated deployment. Metadata-bearing fixtures use isolated deployment directly. The chunks retain the terminal receipt only. They do not supply a separate bulk receipt or a successful post-deploy version query for rejected components.
- `baseline.jsonl` and `candidate.jsonl` contain the bound fast-runner results for this cluster. Each chunk/version group used its own exact ID list. Baseline binary SHA-256 `c0151a229f9c1df71b79e4aa24f23a0b8a23def7641e39e0628b791022ff0c03`. Cluster candidate `072bb90077a8597903c5ae16703fc4d95b618245530190b3726f48ad99684aa5`. The assembled branch replay used `c40daa1f868e9bf561d7a949ab6cf870f5b9b609b31f75ea792c6ae3e58cc936` and reproduced every candidate outcome.
- This checkout had no authenticated Salesforce connection for a fresh method capture. The changes cover deployment checking, compiler diagnostics and grid replay. They leave method behavior untested for these native rejections.

## Reproduce

From the repository root, build the debug overlay and run the exact-key replay on the desired revision. Use a separate output directory for each revision.

```sh
python3 advisor/oracle/fold11-deployment/tools/build-oracle-glade.py . --out /tmp/glade-deploy-oracle
python3 advisor/oracle/fold11-deployment/replay_deploy_keys.py advisor/oracle/fold11-deployment/native-deploy-dependency-both-rejected/keys.tsv --binary /tmp/glade-deploy-oracle --out /tmp/native-deploy-dependency-both-rejected-replay
```

Verify the published counts against the chunk receipts with `python3 advisor/oracle/fold11-deployment/verify_deploy_receipts.py advisor/oracle/fold11-deployment/native-deploy-dependency-both-rejected`. The verifier uses the indexed `native.jsonl`. The replay checks each staged payload and scratch definition against its indexed digest and writes `glade.jsonl` and `diff.jsonl`. To repeat the baseline, use the baseline checkout's build script, manifests and fast runner with a copy of the exact-key driver and keys. The isolated cluster build passed TestSavedFieldDeploymentLocations, TestSavedStandardObjectsGridNativeConformance and TestSavedStandardObjectGatesRespectProjectTypes. The assembled branch passed the same tests and all six grid Python tests.

The repository-wide guard reported the same existing conformance Markdown file on the pinned base and candidate. Its separate public campaign scan reached the default ten-minute timeout. The focused deployment tests completed. The local PR check failed its ABI check. It requires SemanticABI and testRuntimeCacheABI bumps, which the repository instructions reserve for the release cut. Its checks for formatting and removed assertions passed.

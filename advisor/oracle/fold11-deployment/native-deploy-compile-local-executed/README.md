# native-deploy-compile-local-executed

Compared 67 exact probe/API pairs from baseline `3c74e07a3c6989cfce82093fc70da502ece953a5`. **61 deployment findings fixed, 6 open.** For each fixed key the candidate rejects the staged fixture before test execution and matches every native component type, full name, filename, error message, line and column, including repeated errors and dependent classes.

The unmodified `oracle-diff.py` comparison reports **0 equal and 67 different** at baseline and candidate. Salesforce records deployment timestamps and lifecycle fields in a different envelope from Glade's diagnostics. The deployment counts above measure component failures only. The original native receipts and the strict comparison remain available for every key. None of these native receipts contains a method outcome.

| Native finding | Keys | Candidate deployment |
| --- | ---: | --- |
| The permission set group names an absent local muting permission set | 19 | The group fails before method selection. |
| A companion Apex class queries an undeclared Knowledge data category group | 38 | The whole-project check reports all 11 failures per key before method selection. |
| Saved Apex calls Network.createExternalUserAsync below API 54 | 4 | Both spellings of the receiver fail at the call. The two dependent test classes report their invalid dependencies. |
| Another operation was already calculating sharing | 6 | The local fixture executes. The native receipt has no component identity or method result. |

The last six keys all belong to loose-6f74e0c67033ef815e25969c at APIs 51–56. The original chunk records a method result for the same fixture at API 50 and at APIs 57–68. I searched all 4,432 grid manifest entries for the same shape, entry method, source (allowing the generated entry class to be renamed) and dependencies. Only this fixture matched. An authenticated rerun at each affected API is needed to compare method results. Earlier captures of the complete permission and Knowledge projects use different dependency closures.

## Fixture and capture evidence

- `keys.tsv` indexes the original `grid-retriage-int6/chunks/chunk-NN.jsonl` by probe and version. Its native digest covers the entire unchanged outcome serialized as compact, sorted-key JSON. The staged digest covers the sorted map of relative metadata paths to file SHA-256 values. Its shape digest covers the resolved scratch definition.
- `fixtures.json` lists the entry, declaring classes, non-class metadata, scratch definition, and original manifest chunk for each probe. Sidecars stage every Apex class at the row API for these keys. Dependency files retain their authored contents except versioned page or trigger sidecars.
- I reconstructed the isolated native deployment using the campaign fast runner at `9b8c34218e8e28180881aa2ab08db2760a35507e`, stopping at the Salesforce transport boundary. Every staged class, sidecar and metadata file matched the local payload byte for byte. The native runner uses Metadata API 68.0 for transport. For plain class-only fixtures the first bulk path admits partial success and checks saved class versions. I verified the same individual class bodies and API versions in its Metadata API payload. Failed units fall back to isolated deployment. Metadata-bearing fixtures use isolated deployment directly. The chunks retain the terminal receipt only. They do not supply a separate bulk receipt or a successful post-deploy version query for rejected components.
- `baseline.jsonl` and `candidate.jsonl` contain the bound fast-runner results for this cluster. Each chunk/version group used its own exact ID list. Baseline binary SHA-256 `c0151a229f9c1df71b79e4aa24f23a0b8a23def7641e39e0628b791022ff0c03`. Cluster candidate `e1d1eef3f96740a70144b4ef28ea154f2bd99fbda39dea3c4bca58031b930f3a`. The assembled branch replay used `c40daa1f868e9bf561d7a949ab6cf870f5b9b609b31f75ea792c6ae3e58cc936` and reproduced every candidate outcome.
- This checkout had no authenticated Salesforce connection for a fresh method capture. The changes cover deployment checking, compiler diagnostics and grid replay. They leave method behavior untested for these native rejections.

## Reproduce

From the repository root, build the debug overlay and run the exact-key replay on the desired revision. Use a separate output directory for each revision.

```sh
python3 advisor/oracle/fold11-deployment/tools/build-oracle-glade.py . --out /tmp/glade-deploy-oracle
python3 advisor/oracle/fold11-deployment/replay_deploy_keys.py advisor/oracle/fold11-deployment/native-deploy-compile-local-executed/keys.tsv --binary /tmp/glade-deploy-oracle --out /tmp/native-deploy-compile-local-executed-replay
```

Verify the published counts against the chunk receipts with `python3 advisor/oracle/fold11-deployment/verify_deploy_receipts.py advisor/oracle/fold11-deployment/native-deploy-compile-local-executed`. The verifier uses the indexed `native.jsonl`. The replay checks each staged payload and scratch definition against its indexed digest and writes `glade.jsonl` and `diff.jsonl`. To repeat the baseline, use the baseline checkout's build script, manifests and fast runner with a copy of the exact-key driver and keys. The isolated cluster build passed the saved Network API boundary and muting permission set tests. The assembled branch passed the Knowledge data category regression and all six grid Python tests.

The repository-wide guard reported the same existing conformance Markdown file on the pinned base and candidate. Its separate public campaign scan reached the default ten-minute timeout. The focused deployment tests completed. The local PR check failed its ABI check. It requires SemanticABI and testRuntimeCacheABI bumps, which the repository instructions reserve for the release cut. Its checks for formatting and removed assertions passed.

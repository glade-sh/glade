# Case sharing at API 50.0

The original run created a default Developer org and deployed the Case object, sharing rule, group, queue, trigger and helpers. At API 50.0 the reader saw both Cases, including the control outside the rule. The trigger counted zero rule shares. The original manifest and outcome are at `5c5dde830e4d1d12ff5f9bb42af1484f826b1e01:grid-retriage-int6/oracle-root/manifest-chunk-03.jsonl:142` and `internal/apextest/testdata/conformance/case_phase/case-approval-test-phase/org.tsv:2`.

The subsequent deployments at APIs 51.0 through 56.0 each reported a conflict with another sharing calculation. The retained outcomes start at `5c5dde830e4d1d12ff5f9bb42af1484f826b1e01:grid-retriage-int6/chunks/chunk-03.jsonl:2431`.

The private-org fixture specified Case sharing at org creation. Its API 62.0 and 67.0 tests denied both reads. Glade returned the same denial with private sharing at each Apex API from 50.0 through 68.0. With ReadWriteTransfer at API 50.0, Glade reproduced the entire original assertion. The fixture settings and rows are in `internal/apextest/testdata/conformance/case_phase/project-scratch-def.json` and `internal/apextest/testdata/conformance/case_phase/observations.tsv`.

On 2026-12-02 the Salesforce API 50.0 test reproduced the original assertion twice on a fresh default Developer scratch org. Both the ReadWriteTransfer and Private metadata deployments succeeded. In each case EntityDefinition.InternalSharingModel still read ReadWriteTransfer immediately before the test. The effective sharing settings and matching assertions are in `internal/apextest/testdata/conformance/case_phase/case-approval-test-phase/sharing-controls.tsv`.

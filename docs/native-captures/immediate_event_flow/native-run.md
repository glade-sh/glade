# Immediate event delivery with an active subscriber

On 2026-11-28, the Developer scratch-org capture ran `ImmediateEventFlowProbeTest.observe` at Apex APIs 56.0, 62.0, 65.0 and 67.0. The capture deployed version 1 of `ImmediateNoticeCapture` as an active API 62.0 Flow and redeployed the Apex classes for each source API. Both counts before delivery were zero. All four counts after delivery were one.

The observations in `internal/apextest/testdata/conformance/immediate_event_flow/active_flow/org.tsv` come from commit `c2ea5208db84231a7553904aa53e1454f216ceef`, `advisor/oracle/grid-flow-harness/org.tsv`, lines 2, 3, 4 and 9. The accompanying README records the deployment, activation and scratch-org deletion.

The earlier API 56.0 and 65.0 captures recorded six zero counts with the same authored Flow, receiver and probe. They omit the deployed Flow's activation state. The cause of those two results remains unverified. The original assertion payloads are at commit `07c3e815b317e6a8d85478e765361631a2eb43f9`, `grid-retriage-int6/chunks/chunk-02.jsonl`, lines 3530 and 3531.

Glade already matched all six active-subscriber counts at Apex APIs 56.0, 62.0, 65.0 and 67.0 on parent commit `481bd9787`. A control that changed only the Flow status to Draft returned all six zero counts at both versions.

On 2026-12-02 the API 56.0 Salesforce test returned the same six zeros after a Draft deployment. A Tooling API query confirmed that the Flow definition had no active version. After activation, the counts matched the positive recapture at APIs 56.0 and 65.0. The status readbacks and exact observations are in `internal/apextest/testdata/conformance/immediate_event_flow/active_flow/activation.tsv`.

# Saved-class override access observations

A fresh Developer scratch org was created for 30 days on a campaign Dev Hub
and deleted and verified gone. Capture ran on 2026-11-24 with Salesforce CLI
2.159.7. The standard campaign harness used a Salesforce CLI invocation
adjusted to request 30 days. The source and rows are in
`internal/apextest/testdata/conformance/apex_access_modifier_boundary/`.
The omitted-access top-level override of a protected method was rejected at
both 64.0 and 65.0 for reducing visibility. The current sweep uses a public
base method and is a different shape. OBS failures are intentional.

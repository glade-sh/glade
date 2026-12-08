# Omitted override access at the floor

A fresh Developer scratch org was created for 30 days on a campaign Dev Hub
and deleted and verified gone. Capture ran on 2026-11-24 with Salesforce CLI
2.159.7. The standard campaign harness used a Salesforce CLI invocation
adjusted to request 30 days. Source, rows and run facts are in
`internal/apextest/testdata/conformance/override_access_floor/`.
The omitted-access override of a public method was rejected for reducing
visibility at 50.0 and 63.0. The same shape was rejected at 64.0 and 65.0
in `pagination_and_override_versions`. OBS assertion failures are intentional.

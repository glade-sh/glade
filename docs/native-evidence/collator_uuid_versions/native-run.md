# Collator and UUID saved-class observations

A fresh Developer scratch org was created for 30 days on a campaign Dev Hub
and deleted and verified gone. Capture ran on 2026-11-24 with Salesforce CLI
2.159.7. The standard campaign harness used a Salesforce CLI invocation
adjusted to request 30 days. Source, rows and run facts are in
`internal/apextest/testdata/conformance/collator_uuid_versions/`.
Collator sorted the captured two-string list at 58.0 and 59.0. UUID.randomUUID
matched the captured version-4 and variant-bit pattern at 59.0 and 60.0.
OBS assertion failures intentionally record observations.

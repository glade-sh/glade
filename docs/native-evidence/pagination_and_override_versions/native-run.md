# Pagination and override saved-class observations

A fresh Developer scratch org was created for 30 days on a campaign Dev Hub,
then deleted and verified gone. The standard campaign harness used a
Salesforce CLI invocation adjusted to request 30 days. Capture ran on
2026-11-24 with Salesforce CLI 2.159.7. Source, rows and run facts are in
`internal/apextest/testdata/conformance/pagination_and_override_versions/`.
The single-String pagination factory returned non-null at 50.0, 60.0 and
61.0. An omitted-access override of a public method was rejected as reducing
visibility at both 64.0 and 65.0. OBS assertion failures are intentional.

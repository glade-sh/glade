# Apex saved-class boundary observations

A fresh Developer scratch org on a campaign Dev Hub was created for 30 days
and deleted and verified gone after capture. Capture ran 2026-11-24 01:07–01:09 UTC
with Salesforce CLI 2.159.7. The capture wrapper used the standard campaign
harness with its Salesforce CLI invocation adjusted to request 30 days.

Rows and source are in `internal/apextest/testdata/conformance/apex_version_boundary_capture/`.
The assertion failures carrying OBS markers deliberately report observations.
The URL rows are omitted because redaction truncated one row. The access probe
uses a public base method and does not isolate the omitted-access boundary.
See RUN-FACTS.txt for versions, route, deployment mode and limitations.

# Batch callout marker identity

2026-11-26. Developer scratch org, API 68.0 project metadata and anonymous route.
Deployed the project and ran ReviewMarkerTest.customMarker. Its observation
assertion reported MARKER_CAPS|0,0,0. Submitted anonymous.apex, then queried
Account.Description for Name = 'Review marker anonymous' after the batch finished.
The stored value was 0,0,0. Deleted the scratch org after capture.

[Captured rows](../../../internal/apextest/testdata/conformance/batch_callout_marker/org.tsv)

Salesforce Developer scratch org, API 65.0, 2026-11-26.
Captured an after-update Lead trigger on both direct anonymous Apex and a saved
@IsTest method. Enabling or disabling Require Validation for Converted Leads
produced identical observations.
The saved test uses an assertion to transport the observation.
Each entry contains the status code, detail message, and field names.

[Captured rows](../../../internal/apextest/testdata/conformance/lead_convert_trigger_errors/org.tsv)

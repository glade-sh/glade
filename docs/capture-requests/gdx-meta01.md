# Capture request: gdx-meta01 (Metadata REST check-only deploy with RunSpecifiedTests)

No native row in this repo records the Metadata REST `deployRequest` response
shape for a check-only multipart deploy that runs named tests. Existing rows
(`internal/apextest/testdata/conformance/owner_contact_user_mode.json`,
`docs/native-captures/standard_insert_field_grants/native-run.md`) capture
Apex test outcomes through `sf project deploy start --dry-run`, not the REST
multipart request or its polled `runTestResult` JSON. `g2p_writes/org.tsv`
covers JSON-body `deployRequest` errors only.

Until this capture lands, the local server refuses deploys whose
`testLevel` runs tests (or that list `runTests`) with HTTP 501
`UNSUPPORTED_FEATURE`, instead of reporting `Succeeded` with no tests run.

## Probe

Scratch org with custom object `Dock_Inspection__c` (fields
`Inspected_Units__c` Number, `Seal_Intact__c` Checkbox). For each class
`apiVersion` in {60.0, 67.0} and each expected value in {'19' (pass), '20'
(fail)}, four requests in all:

1. `POST /services/data/v67.0/metadata/deployRequest`,
   `Content-Type: multipart/form-data; boundary=B`, parts:
   - `name="entity_content"`, `application/json`:
     `{"deployOptions":{"checkOnly":true,"rollbackOnError":true,"singlePackage":true,"testLevel":"RunSpecifiedTests","runTests":["GladeDxHttpCheckTest"]}}`
   - `name="file"; filename="glade-dx.zip"`, `application/zip`: package.xml
     (ApexClass: GladeDxHttpCheck, GladeDxHttpCheckTest,
     GladeDxHttpUnselectedTest; version 67.0) plus `classes/*.cls` and
     `*.cls-meta.xml` as in the glade-dx META-01 scenario.
2. Repeat step 1 with the options part named `json` instead of
   `entity_content`.
3. Poll `GET .../metadata/deployRequest/<id>?includeDetails=true` until
   `done` is true.

## Record

- Step 1 and 2: HTTP status and full response body.
- Each poll: HTTP status; the final body in full (redact ids to their key
  prefix), in particular `status`, `success`, `checkOnly`,
  `numberComponentErrors`, `numberTestsTotal`, `numberTestsCompleted`,
  `numberTestErrors`, `details.componentSuccesses`,
  `details.componentFailures`, and every key of `details.runTestResult`
  (`numTestsRun`, `numFailures`, `successes[]` and `failures[]` rows with all
  their keys, including `message`, `stackTrace`, `time`, `namespace`).
- The response with `includeDetails` omitted, for the same job.
- Confirm by SOQL that no `Dock_Inspection__c` row and no new ApexClass
  remain after each check-only job.

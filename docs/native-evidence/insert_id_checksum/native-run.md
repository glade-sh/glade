Captured on 2026-11-26 in a fresh Salesforce Developer scratch org with Field Service.
The capture deployed DmlMiscBlockingControl at each API in org.tsv. Execute
Anonymous and a saved @IsTest at the same API each recorded the assertion
message from `System.assert(false, 'OBS|' + DmlMiscBlockingControl.observe());`.

The observer reports only the status codes from partial Database.insert.
The scratch org was deleted after capture.

[Captured rows](../../../internal/apextest/testdata/conformance/insert_id_checksum/org.tsv)

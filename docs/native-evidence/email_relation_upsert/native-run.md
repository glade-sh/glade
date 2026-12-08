# Partial email relation upsert

Captured 2026-11-26 in a fresh Salesforce Developer scratch org.
The saved observer and test classes were compiled at APIs 62.0, 67.0, and 68.0.
At each API, Tooling Execute Anonymous and the Apex test runner invoked the
same partial Database.upsert probe. org.tsv records the assertion's JSON
payload. The observer compares record IDs and projects only booleans and counts.
The scratch org was deleted and its removal verified.

[Captured rows](../../../internal/apextest/testdata/conformance/email_relation_upsert/org.tsv)

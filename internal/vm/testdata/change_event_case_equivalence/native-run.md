# Change event names for case-equivalent parent references

Captured 2026-11-30 on a Developer scratch org with Salesforce CLI.
A deployment naming the object `Probe__C` failed at API 67.0. A deployment using
`Probe__c` succeeded with a text field, `Marker__c`. Apex references in the
case table use the uppercase suffix. Glade's local regression stores the
parent definition with that suffix to exercise equivalent schema spellings.

Anonymous probes used Tooling API executeAnonymous at the API in each row.
The named probes used a saved `@IsTest` class at the row's API and a subscriber
compiled at 62.0. The payload case passed when exactly one audit record was
written by the subscriber after it read `Marker__c` from the delivered event.

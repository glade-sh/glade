# ContentVersion inserts and first publish locations

Captured 2026-11-30, 14:17–14:19 UTC in a fresh Developer Edition scratch org
with standard Salesforce Files, an empty feature list and default settings.
Each run used a new Account and the same client filename for both saves.
The only deployed metadata was the synthetic test classes. Scratch-org
deletion succeeded and the Dev Hub returned zero matching active scratch orgs.

For each row in `cases.tsv`, the `id` supplies the Apex string variable
`mode` used by `publish.apex`. Anonymous captures ran `sf apex run` with
the row's API version and recorded `System.debug('OBS|' + observation)`.
For the saved route, a test class compiled at each API contained the same
body in a method taking `mode`. One test method per input emitted
`System.assert(false, 'OBS|' + observation)`. Synchronous
`sf apex run test` results supplied the observation from each assertion.

The explicit link queries select the target Account only. The document
count counts distinct document IDs read back from the inserted versions.
The version count includes every version on those documents. The final
flag compares the original link ID and document ID after the second save.
Error outcomes include the DML status code, message and reported field.

Two independent inserts with the same publish location produced two
versions, two documents and two target links. Without a location, the
same inserts produced two documents and zero target links. Reusing the
first document ID produced two versions and kept the original target link
when the location was omitted or explicitly null.

The pinned Glade build at `e15f33b0d4587649bac58b319829bd2ef8fb708f`
matched these controls at all three APIs. On anonymous Apex it accepted
the two inputs that set a location on a later version. Using the original
Account produced a second target link. Using another Account left one link
on the original target. Both inputs created a second version. Salesforce
rejected both and retained the original version and link on both routes.

# List to SObject cast context row

Chunk 10 holds the child query cast probe at API 50.0 through 68.0. Exact
replay compared 19 keys, fixed zero, and left 19 open. No code changed.

Native and Glade both report the `System.TypeException` for the
`List<DootSecQ3ChildB1031__c>` to `SObject` cast at the query stage. They
also agree on namespace, time zone, locale, API and the masked user and org
Ids. The only difference is the running profile Id in the probe's context
block. Native ran in two orgs: one profile Id for API 50.0 through 59.0 and
another for 60.0 through 68.0. Glade reports its own administrator profile
Id. With the `00e` Id masked, all 19 rows match.

The probe masks user and org Ids itself but not the profile Id. This is org
identity, not behavior, so these keys stay open.

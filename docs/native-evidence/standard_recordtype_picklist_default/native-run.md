Synthetic capture, 2026-11-23. Fresh 1-day Enterprise scratch orgs with PublicSectorAccess. A record type's default picklist value applied on insert to a custom object (P__c), Account (Industry) and BusinessLicenseApplication (Category), with an explicit RecordTypeId and, for the custom object and Category, without one. UnitOfMeasure without Type inserted with Type Period. The first org without a permission set granting the record types answered INVALID_CROSS_REFERENCE_KEY for the explicit Ids; its rows are not kept. Rows x_norecordtype show P__c defaulted without RecordTypeId; Glade's Apex insert mode does not model that and the test skips it. Orgs deleted and verified gone.
Second route, 2026-11-23: the same cases run from one @IsTest class (org-istest.tsv) gave the same values as the anonymous rows. The permission-set variant needs the set assigned to the running user; Glade applies glade.yml test.permissionSets to test runs only, so the custom-object anonymous row is checked on the IsTest route.

Developer follow-up, 2026-11-30. The Developer scratch definition enabled
PublicSectorAccess and RecordTypes. At APIs 67.0 and 68.0, the anonymous block
and a saved class each inserted `X__c(Name = 'a')` and queried
`SELECT P__c FROM X__c WHERE Id = :x.Id`. Execute Anonymous and a saved
`@IsTest` class both invoked the saved query. The test emitted its observation
through a deliberate assertion failure.

With RTP deployed and zero assignments, direct anonymous SOQL failed compilation
and the saved query raised QueryException on both entry routes. With one
assignment, all three routes returned the default picklist value B. The
`developer_saved_query/org.tsv` table records those results.

The follow-up was repeated at APIs 62.0 through 68.0 on a Developer scratch
org with the same features. At APIs 62.0–66.0, zero assignments rejected
inline anonymous SOQL at compilation and returned null from the saved class
on both entry routes. One assignment returned B on all three routes. The
67.0–68.0 outcomes matched the previous capture. The scratch org was deleted.

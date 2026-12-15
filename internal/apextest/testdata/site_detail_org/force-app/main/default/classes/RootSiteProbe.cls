@IsTest(SeeAllData=true)
private class RootSiteProbe {
    @IsTest static void configuredSiteDetail() {
        List<Site> sites = [SELECT Id FROM Site WHERE UrlPathPrefix = null LIMIT 1];
        System.assert(!sites.isEmpty(), 'The test requires a configured site');

        Site root = [SELECT Id, Name FROM Site WHERE UrlPathPrefix = null LIMIT 1];
        System.assertEquals('SyntheticRoot', root.Name);
        SiteDetail detail = [SELECT DurableId, SecureUrl FROM SiteDetail WHERE DurableId = :root.Id];
        System.assertEquals(String.valueOf(root.Id).substring(0, 15), detail.DurableId);
    }

    @IsTest static void emptySiteOrg() {
        System.assertEquals(0, [SELECT COUNT() FROM Site]);
        try {
            Integer count = [SELECT COUNT() FROM SiteDetail];
            System.assert(false, 'Expected the SiteDetail filter requirement before deployment');
        } catch (QueryException expected) {
            System.assertEquals('MALFORMED QUERY: SiteDetail: a filter on a reified column is required', expected.getMessage());
        }
        List<Site> sites = [SELECT Id FROM Site WHERE UrlPathPrefix = null LIMIT 1];
        System.assert(sites.isEmpty());
        try {
            Site root = [SELECT Id FROM Site WHERE UrlPathPrefix = null LIMIT 1];
            System.assert(false, 'Expected an empty singleton query to throw');
        } catch (QueryException expected) {
            System.assertEquals('List has no rows for assignment to SObject', expected.getMessage());
        }
    }

    @IsTest static void deployedSiteVisible() {
        System.assertEquals(1, [SELECT COUNT() FROM Site WHERE Name = 'SyntheticRoot'],
            'The deployed CustomSite must be queryable by name');
    }
}

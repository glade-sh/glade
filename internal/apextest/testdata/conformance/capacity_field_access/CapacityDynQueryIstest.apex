// Dynamic SOQL naming WorkCapacityUsage.ServiceTerritoryId in a saved test.
// HEAD: 'ok|ok' at 55-58. Merge base: 'System.QueryException|System.QueryException'.
// Passed means Salesforce agrees with HEAD.
@IsTest
private class CapacityDynQueryIstest {
    static String run(String soql) {
        try {
            Database.query(soql);
            return 'ok';
        } catch (Exception e) {
            return e.getTypeName();
        }
    }
    @IsTest
    static void probe() {
        String got = run('SELECT Id, ServiceTerritoryId FROM WorkCapacityUsage')
            + '|' + run('SELECT Id FROM WorkCapacityUsage WHERE ServiceTerritoryId = null');
        System.assertEquals('ok|ok', got);
    }
}

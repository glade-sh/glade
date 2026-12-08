@IsTest private class G2AggBinds{{api}} {
    @TestSetup static void seed() {
        Map<String,Object> binds = new Map<String,Object>{'key' => null};
        List<Account> rows = Database.queryWithBinds('SELECT Id, (SELECT Id FROM Contacts), (SELECT Id FROM Opportunities) FROM Account WHERE Id = :key', binds, AccessLevel.SYSTEM_MODE);
    }
    @IsTest static void first() {
        System.assert(false, 'G2COUNT|' + Limits.getQueries() + ',' + Limits.getAggregateQueries());
    }
    @IsTest static void second() {
        System.assert(false, 'G2COUNT|' + Limits.getQueries() + ',' + Limits.getAggregateQueries());
    }
}

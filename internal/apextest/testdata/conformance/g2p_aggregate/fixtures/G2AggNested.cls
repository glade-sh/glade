@IsTest private class G2AggNested{{api}} {
    @TestSetup static void seed() {
        List<Account> rows = [SELECT Id, (SELECT Id, (SELECT Id FROM Cases) FROM Contacts) FROM Account WHERE Id = null];
    }
    @IsTest static void first() {
        System.assert(false, 'G2COUNT|' + Limits.getQueries() + ',' + Limits.getAggregateQueries());
    }
    @IsTest static void second() {
        System.assert(false, 'G2COUNT|' + Limits.getQueries() + ',' + Limits.getAggregateQueries());
    }
}

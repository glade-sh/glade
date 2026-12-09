@IsTest private class G2AggWindow{{api}} {
    @TestSetup static void seed() {
        List<Account> beforeWindow = [SELECT Id, (SELECT Id FROM Contacts) FROM Account WHERE Id = null];
        Test.startTest();
        List<Account> inside = [SELECT Id, (SELECT Id FROM Contacts), (SELECT Id FROM Opportunities) FROM Account WHERE Id = null];
        Test.stopTest();
        List<Account> afterWindow = [SELECT Id, (SELECT Id FROM Contacts) FROM Account WHERE Id = null];
    }
    @IsTest static void first() {
        System.assert(false, 'G2COUNT|' + Limits.getQueries() + ',' + Limits.getAggregateQueries());
    }
    @IsTest static void second() {
        System.assert(false, 'G2COUNT|' + Limits.getQueries() + ',' + Limits.getAggregateQueries());
    }
}

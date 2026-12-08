@IsTest private class G2AggBoundary{{api}} {
    @TestSetup static void seed() {
        for (Integer j=0; j<74; j++) {
            List<Account> rows = [SELECT Id, (SELECT Id FROM Contacts), (SELECT Id FROM Opportunities), (SELECT Id FROM Cases), (SELECT Id FROM Tasks) FROM Account WHERE Id = null];
        }
    }
    @IsTest static void atBoundary() {
        List<Account> rows = [SELECT Id, (SELECT Id FROM Contacts), (SELECT Id FROM Opportunities), (SELECT Id FROM Cases), (SELECT Id FROM Tasks) FROM Account WHERE Id = null];
        System.assert(false, 'G2COUNT|' + Limits.getQueries() + ',' + Limits.getAggregateQueries());
    }
    @IsTest static void beyondBoundary() {
        List<Account> rows = [SELECT Id, (SELECT Id FROM Contacts), (SELECT Id FROM Opportunities), (SELECT Id FROM Cases), (SELECT Id FROM Tasks) FROM Account WHERE Id = null];
        List<Account> finalRows = [SELECT Id, (SELECT Id FROM Contacts) FROM Account WHERE Id = null];
        System.assert(false, 'G2COUNT|' + Limits.getQueries() + ',' + Limits.getAggregateQueries());
    }
}

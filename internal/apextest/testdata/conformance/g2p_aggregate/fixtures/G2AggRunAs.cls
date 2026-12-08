@IsTest private class G2AggRunAs{{api}} {
    @TestSetup static void seed() {
        System.runAs(new User(Id=UserInfo.getUserId())) {
            List<Account> rows = [SELECT Id, (SELECT Id FROM Contacts), (SELECT Id FROM Opportunities) FROM Account WHERE Id = null];
        }
    }
    @IsTest static void first() {
        System.assert(false, 'G2COUNT|' + Limits.getQueries() + ',' + Limits.getAggregateQueries());
    }
    @IsTest static void second() {
        System.assert(false, 'G2COUNT|' + Limits.getQueries() + ',' + Limits.getAggregateQueries());
    }
}

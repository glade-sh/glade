@IsTest
private class AggregateCounterReuse {
    @TestSetup static void setup() {
        List<Account> rows = [SELECT Id, (SELECT Id FROM Contacts), (SELECT Id FROM Opportunities) FROM Account WHERE Id = null WITH SYSTEM_MODE];
    }
    @IsTest static void firstMethod() { observe(); }
    @IsTest static void secondMethod() { observe(); }

    static void observe() {
        String beforeTest = counters();
        Test.startTest();
        String start = counters();
        List<Account> rows = [SELECT Id, (SELECT Id FROM Contacts) FROM Account WHERE Id = null WITH SYSTEM_MODE];
        String duringTest = counters();
        Test.stopTest();
        String restored = counters();
        rows = [SELECT Id, (SELECT Id FROM Contacts) FROM Account WHERE Id = null WITH SYSTEM_MODE];
        System.assert(false, 'AGG_REUSE|' + beforeTest + '|' + start + '|' + duringTest + '|' + restored + '|' + counters());
    }

    static String counters() {
        return Limits.getQueries() + ',' + Limits.getAggregateQueries();
    }
}

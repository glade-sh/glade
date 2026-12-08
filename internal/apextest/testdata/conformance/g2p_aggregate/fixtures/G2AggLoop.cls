@IsTest private class G2AggLoop{{api}} {
    @TestSetup static void seed() {
        for (Account row : [SELECT Id, (SELECT Id FROM Contacts), (SELECT Id FROM Opportunities) FROM Account WHERE Id = null]) { System.assert(false, 'unexpected matching row'); }
    }
    @IsTest static void first() {
        System.assert(false, 'G2COUNT|' + Limits.getQueries() + ',' + Limits.getAggregateQueries());
    }
    @IsTest static void second() {
        System.assert(false, 'G2COUNT|' + Limits.getQueries() + ',' + Limits.getAggregateQueries());
    }
}

@IsTest private class G2AggFailure{{api}} {
    @TestSetup static void seed() {
        Boolean caught = false;
        try {
            Account absent = [SELECT Id, (SELECT Id FROM Contacts) FROM Account WHERE Id = null];
        } catch (QueryException err) {
            caught = true;
        }
        System.assert(caught, 'Expected empty single-record query to throw');
    }
    @IsTest static void first() {
        System.assert(false, 'G2COUNT|' + Limits.getQueries() + ',' + Limits.getAggregateQueries());
    }
    @IsTest static void second() {
        System.assert(false, 'G2COUNT|' + Limits.getQueries() + ',' + Limits.getAggregateQueries());
    }
}

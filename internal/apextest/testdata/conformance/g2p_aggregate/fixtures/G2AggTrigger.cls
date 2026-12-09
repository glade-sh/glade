@IsTest private class G2AggTrigger{{api}} {
    @TestSetup static void seed() {
        insert new Account(Name='G2_trigger_{{api}}');
    }
    @IsTest static void first() {
        System.assert(false, 'G2COUNT|' + Limits.getQueries() + ',' + Limits.getAggregateQueries());
    }
    @IsTest static void second() {
        System.assert(false, 'G2COUNT|' + Limits.getQueries() + ',' + Limits.getAggregateQueries());
    }
}

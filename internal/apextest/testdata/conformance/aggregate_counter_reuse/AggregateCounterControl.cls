@IsTest
private class AggregateCounterControl {
    @IsTest static void withoutSetup() {
        System.assert(false, 'AGG_CONTROL|' + Limits.getQueries() + ',' + Limits.getAggregateQueries());
    }
}

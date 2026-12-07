@IsTest
private class RvPeAlternateTest {
    static void capture(Boolean immediate, String route) {
        Test.startTest();
        Database.SaveResult published;
        if (immediate) {
            published = EventBus.publish(new RvPeImmediate__e(Route__c=route));
        } else {
            published = EventBus.publish(new RvPeCommit__e(Route__c=route));
        }
        Test.stopTest();

        List<String> phases = new List<String>();
        for (RvPeLog__c observation : [SELECT Name FROM RvPeLog__c ORDER BY CreatedDate, Id]) {
            phases.add(observation.Name);
        }
        String shape = immediate ? 'immediate' : 'aftercommit';
        System.debug(LoggingLevel.WARN, 'INT6|rv-pe-other-flow-order|' + shape + '|' +
            route + '|' + published.isSuccess() + '|' + JSON.serialize(phases));
    }

    @IsTest static void immediateCreate() { capture(true, 'observe'); }
    @IsTest static void commitInvocable() { capture(false, 'observe'); }
    @IsTest static void immediateFiltered() { capture(true, 'filtered'); }
    @IsTest static void commitFiltered() { capture(false, 'filtered'); }
}

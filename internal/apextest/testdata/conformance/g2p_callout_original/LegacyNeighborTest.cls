@IsTest private class LegacyNeighborTest {
    private static void publish(String value) {
        EventBus.publish(new CapturePulse__e(Key__c=value, RunKey__c='callout control'));
    }
    @IsTest static void emptyWindow() {
        Test.startTest();
        Test.stopTest();
    }
    @IsTest static void explicitDelivery() {
        publish('accept');
        Test.getEventBus().deliver();
    }
    @IsTest static void stopDelivery() {
        Test.startTest();
        publish('accept');
        Test.stopTest();
    }
    @IsTest static void rejectedFlowDecision() {
        Test.startTest();
        publish('reject');
        Test.stopTest();
    }
    @IsTest static void zObserve() {
        System.assertEquals('System.CalloutException|false|false|false', Probe.callAfterRollback());
    }
    private static void rollback() {
        Savepoint sp = Database.setSavepoint();
        insert new Account(Name='prior work');
        Database.rollback(sp);
    }
    @IsTest static void zSplit() {
        Test.setMock(HttpCalloutMock.class, new Probe.Reply());
        rollback();
        HttpRequest req = new HttpRequest();
        req.setEndpoint('https://native.invalid');
        req.setMethod('GET');
        try { new Http().send(req); }
        catch (CalloutException e) { System.assert(false, 'CALLOUT|' + e.getMessage()); }
    }

    @IsTest static void aObserve() {
        System.assertEquals('System.CalloutException|false|false|false', Probe.callAfterRollback());
    }
    @IsTest static void sameMethod() {
        stopDelivery();
        zObserve();
    }
}

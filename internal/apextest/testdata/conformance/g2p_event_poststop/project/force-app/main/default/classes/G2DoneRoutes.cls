@IsTest private class G2DoneRoutes {
    static void observe(String job, Boolean postStop, Boolean deliver) {
        Test.startTest();
        if (postStop) { Test.stopTest(); }
        System.assert(EventBus.publish(new G2Done__e(Note__c = job)).isSuccess());
        if (deliver) { Test.getEventBus().deliver(); }
        if (!postStop) { Test.stopTest(); }
    }
    @IsTest static void explicitFuture() { observe('future', false, true); }
    @IsTest static void explicitQueue() { observe('queue', false, true); }
    @IsTest static void afterDeliverFuture() { observe('future', true, true); }
    @IsTest static void afterDeliverQueue() { observe('queue', true, true); }
    @IsTest static void afterFuture() { observe('future', true, false); }
    @IsTest static void afterQueue() { observe('queue', true, false); }
}

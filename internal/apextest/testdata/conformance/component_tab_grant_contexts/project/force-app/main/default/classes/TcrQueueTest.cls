@IsTest private class TcrQueueTest {
    @IsTest static void probe() {
        Test.startTest();
        System.enqueueJob(new TcrJob());
        Test.stopTest();
        System.assertEquals('rly=2 other=1 two=1', TcrHelper.lastValue, 'OBS queueableOrigin');
    }
}

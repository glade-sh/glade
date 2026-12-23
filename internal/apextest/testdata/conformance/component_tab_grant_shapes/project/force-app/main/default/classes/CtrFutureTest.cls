@IsTest private class CtrFutureTest {
    @IsTest static void probe() {
        Test.startTest();
        CtrFuture.run();
        Test.stopTest();
        System.assertEquals('rly=0 other=1', CtrHelper.lastValue, 'OBS futureOrigin');
    }
}

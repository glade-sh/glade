@IsTest private class CtrBatchTest {
    @IsTest static void probe() {
        Test.startTest();
        Database.executeBatch(new CtrBatch());
        Test.stopTest();
        System.assertEquals('rly=0 other=1', CtrHelper.lastValue, 'OBS batchOrigin');
    }
}

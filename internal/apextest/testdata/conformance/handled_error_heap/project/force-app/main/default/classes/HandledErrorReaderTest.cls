@IsTest
private class HandledErrorReaderTest {
    static void observe(Integer items, Integer headroom) {
        observe(new HandledErrorBatch(items, headroom));
    }

    static void observe(HandledErrorBatch batch) {
        Test.startTest();
        Database.executeBatch(batch, 1);
        Test.stopTest();
        Account captured = [SELECT Description FROM Account WHERE Name = 'Handled error heap probe'];
        System.assert(false, 'HEAPROW|' + captured.Description);
    }

    @IsTest static void sharedPayload() { observe(new HandledErrorBatch(false)); }
    @IsTest static void sharedPayloadCrossing() { observe(new HandledErrorBatch(false, 148)); }
    @IsTest static void distinctPayloads() { observe(new HandledErrorBatch(true)); }
    @IsTest static void noPayload() { observe(0, 8192); }
    @IsTest static void crossing() { observe(32, 32); }
    @IsTest static void ordinary() { observe(32, 8192); }
}

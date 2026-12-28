@IsTest
private class LaterProbeTest {
    @IsTest static void deferred() {
        Test.startTest(); LaterProbe.later(); LaterLog.trace += '/'; Test.stopTest();
        System.assert(false, 'got ' + LaterLog.trace);
    }
    @IsTest static void used() {
        Test.startTest(); LaterProbe.now(); LaterProbe.later(); LaterLog.trace += '/'; Test.stopTest();
        System.assert(false, 'got ' + LaterLog.trace);
    }
    @IsTest static void between() {
        Test.startTest(); LaterProbe.later(); LaterLog.trace += '/'; LaterProbe.now(); Test.stopTest();
        System.assert(false, 'got ' + LaterLog.trace);
    }
}

@IsTest private class RlyStartStopTest {
    @IsTest static void probe() {
        Test.startTest();
        String value = RlyHelper.obs();
        Test.stopTest();
        System.assertEquals('rly=0 other=1', value, 'OBS insideStartStop');
    }
}

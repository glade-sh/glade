@IsTest private class CtsScheduleTest {
    @IsTest static void probe() {
        Test.startTest();
        System.schedule('Cts schedule probe', '0 0 0 1 1 ? 2099', new CtsSchedule());
        Test.stopTest();
        System.assertEquals('rly=0 other=1', CtsHelper.lastValue, 'OBS scheduledOrigin');
    }
}

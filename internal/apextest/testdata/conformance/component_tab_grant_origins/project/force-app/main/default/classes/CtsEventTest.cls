@IsTest private class CtsEventTest {
    @IsTest static void probe() {
        Test.startTest();
        EventBus.publish(new CtsEvt__e());
        Test.stopTest();
        System.assertEquals('rly=0 other=1', CtsHelper.lastValue, 'OBS platformEventOrigin');
    }
}

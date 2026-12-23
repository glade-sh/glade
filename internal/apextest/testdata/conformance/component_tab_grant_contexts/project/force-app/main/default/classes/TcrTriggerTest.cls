@IsTest private class TcrTriggerTest {
    @IsTest static void probe() {
        insert new Account(Name = 'Tcr trigger');
        System.assertEquals('rly=2 other=1 two=1', TcrHelper.lastValue, 'OBS triggerOrigin');
    }
}

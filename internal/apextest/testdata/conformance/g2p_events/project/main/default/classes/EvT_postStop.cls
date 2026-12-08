@IsTest
private class EvT_postStop {
    @IsTest static void obs() {
        EvPub.seedRunner();
        Test.startTest(); Test.stopTest();
        EvPub.publishAll(); Test.getEventBus().deliver();
        System.assert(false, 'OBS|' + EvPub.observations());
    }
}

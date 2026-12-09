@IsTest
private class EvT_explicit {
    @IsTest static void obs() {
        EvPub.seedRunner();
        Test.startTest(); EvPub.publishAll(); Test.getEventBus().deliver(); Test.stopTest();
        System.assert(false, 'OBS|' + EvPub.observations());
    }
}

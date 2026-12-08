@IsTest
private class EvT_postStopPlain {
    @IsTest static void obs() {
        EvPub.seedRunner();
        Test.startTest(); Test.stopTest();
        EvPub.publishAll();
        System.assert(false, 'OBS|' + EvPub.observations());
    }
}

@IsTest
private class EvT_stop {
    @IsTest static void obs() {
        EvPub.seedRunner();
        Test.startTest(); EvPub.publishAll(); Test.stopTest();
        System.assert(false, 'OBS|' + EvPub.observations());
    }
}

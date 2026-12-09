@IsTest
private class EvT_explicitNoStart {
    @IsTest static void obs() {
        EvPub.seedRunner();
        EvPub.publishAll(); Test.getEventBus().deliver();
        String a = EvPub.stages();
        Test.startTest(); Test.stopTest();
        System.assert(false, 'OBS|' + EvPub.observations() + '|before=' + a);
    }
}

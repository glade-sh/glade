@IsTest
private class EvT_runAsOut {
    @IsTest static void obs() {
        EvPub.seedRunner();
        User u = EvPub.makeUser();
        Test.startTest();
        System.runAs(u) {
            Database.insert(new Account(Name = 'OBS-RUNAS'), AccessLevel.SYSTEM_MODE);
            EvPub.publishAll();
        }
        Test.getEventBus().deliver(); Test.stopTest();
        System.assert(false, 'OBS|' + EvPub.observations());
    }
}

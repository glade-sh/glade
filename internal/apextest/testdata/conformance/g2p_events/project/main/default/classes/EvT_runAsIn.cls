@IsTest
private class EvT_runAsIn {
    @IsTest static void obs() {
        EvPub.seedRunner();
        User u = EvPub.makeUser();
        System.runAs(u) {
            Database.insert(new Account(Name = 'OBS-RUNAS'), AccessLevel.SYSTEM_MODE);
            Test.startTest(); EvPub.publishAll(); Test.getEventBus().deliver(); Test.stopTest();
        }
        System.assert(false, 'OBS|' + EvPub.observations());
    }
}

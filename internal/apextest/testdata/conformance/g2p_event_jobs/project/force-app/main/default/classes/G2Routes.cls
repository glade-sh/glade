@IsTest private class G2Routes {
    static void explicitDelivery(String which) {
        Test.startTest(); G2Recorder.publish(which, 'r'); Test.getEventBus().deliver(); Test.stopTest();
        System.assert(false, 'OBS|' + G2Recorder.read('r'));
    }
    @IsTest static void normal() { explicitDelivery('same'); }
    @IsTest static void oldJob() { explicitDelivery('old'); }
    @IsTest static void newJob() { explicitDelivery('new'); }
    @IsTest static void runAsUser() {
        User u = new User(ProfileId = UserInfo.getProfileId(), LastName = 'Capture', Alias = 'g2user',
            Email = 'probe@example.invalid', Username = 'probe.' + System.now().getTime() + '.' + UserInfo.getOrganizationId() + '@example.invalid',
            TimeZoneSidKey = 'GMT', LocaleSidKey = 'en_US', EmailEncodingKey = 'UTF-8', LanguageLocaleKey = 'en_US');
        insert u;
        System.runAs(u) { explicitDelivery('same'); }
    }
    @IsTest static void stop() {
        Test.startTest(); G2Recorder.publish('same', 'r'); Test.stopTest();
        System.assert(false, 'OBS|' + G2Recorder.read('r'));
    }
    @IsTest static void afterStop() {
        Test.startTest(); Test.stopTest(); G2Recorder.publish('same', 'r'); Test.getEventBus().deliver();
        System.assert(false, 'OBS|' + G2Recorder.read('r'));
    }
}

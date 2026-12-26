@IsTest
private class RvwLateTest {
    static User make() {
        Id p = [SELECT Id FROM Profile WHERE Name = 'Standard User'].Id;
        User u = new User(Alias = 'rvwl', Email = 'rvw@example.com', EmailEncodingKey = 'UTF-8', LastName = 'Rvwl', LanguageLocaleKey = 'en_US', LocaleSidKey = 'en_US', ProfileId = p, TimeZoneSidKey = 'America/Los_Angeles',
            Username = 'rvwl' + String.valueOf(System.currentTimeMillis()) + String.valueOf(Math.round(Math.random() * 100000)) + '@example.com');
        System.runAs(new User(Id = UserInfo.getUserId())) { insert u; }
        return u;
    }
    @IsTest static void startStopAfter() {
        User u = make();
        Test.startTest(); System.runAs(u) { System.scheduleBatch(new RvwThrowBatch(u.Id, true), 'rvw', 1); } Test.stopTest();
    }
    @IsTest static void startStopInside() {
        User u = make();
        Test.startTest(); System.runAs(u) { System.scheduleBatch(new RvwThrowBatch(u.Id, true), 'rvw', 1); Test.stopTest(); }
    }
    @IsTest static void startNoStop() {
        User u = make();
        System.runAs(u) { System.scheduleBatch(new RvwThrowBatch(u.Id, true), 'rvw', 1); }
    }
    @IsTest static void startStartOnly() {
        User u = make();
        Test.startTest(); System.runAs(u) { System.scheduleBatch(new RvwThrowBatch(u.Id, true), 'rvw', 1); }
    }
    @IsTest static void startPlainStop() {
        User u = make();
        Test.startTest(); System.scheduleBatch(new RvwThrowBatch(u.Id, true), 'rvw', 1); Test.stopTest();
    }
    @IsTest static void execStopAfter() {
        User u = make();
        Test.startTest(); System.runAs(u) { System.scheduleBatch(new RvwThrowBatch(u.Id, false), 'rvw', 1); } Test.stopTest();
    }
    @IsTest static void execStopInside() {
        User u = make();
        Test.startTest(); System.runAs(u) { System.scheduleBatch(new RvwThrowBatch(u.Id, false), 'rvw', 1); Test.stopTest(); }
    }
    @IsTest static void execNoStop() {
        User u = make();
        System.runAs(u) { System.scheduleBatch(new RvwThrowBatch(u.Id, false), 'rvw', 1); }
    }
    @IsTest static void execStartOnly() {
        User u = make();
        Test.startTest(); System.runAs(u) { System.scheduleBatch(new RvwThrowBatch(u.Id, false), 'rvw', 1); }
    }
    @IsTest static void execPlainStop() {
        User u = make();
        Test.startTest(); System.scheduleBatch(new RvwThrowBatch(u.Id, false), 'rvw', 1); Test.stopTest();
    }
    @IsTest static void schedStopAfter() {
        User u = make();
        Test.startTest(); System.runAs(u) { System.schedule('rvw', '0 0 0 1 1 ? 2035', new RvwThrowSched(u.Id)); } Test.stopTest();
    }
    @IsTest static void schedStopInside() {
        User u = make();
        Test.startTest(); System.runAs(u) { System.schedule('rvw', '0 0 0 1 1 ? 2035', new RvwThrowSched(u.Id)); Test.stopTest(); }
    }
    @IsTest static void schedNoStop() {
        User u = make();
        System.runAs(u) { System.schedule('rvw', '0 0 0 1 1 ? 2035', new RvwThrowSched(u.Id)); }
    }
}

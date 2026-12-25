@IsTest
private class JobLaterT {
    static User other() { String name = 'later' + System.currentTimeMillis() + '@example.com'; return new User(LastName = 'later', Alias = 'later', Email = 'later@example.com', Username = name, ProfileId = [SELECT Id FROM Profile WHERE Name = 'Standard User'].Id, TimeZoneSidKey = 'GMT', LocaleSidKey = 'en_US', EmailEncodingKey = 'UTF-8', LanguageLocaleKey = 'en_US'); }
    static String seen() { return JobLater.trail + 'after: ' + (JobLater.held == null ? 'not called' : String.join(JobLater.held, '')); }
    @IsTest static void byDirect() { Test.startTest(); JobLater.call(); Test.stopTest(); System.assert(false, 'ROWS\nseen: ' + seen()); }
    @IsTest static void byDirectLoud() { JobLater.loud = true; Test.startTest(); JobLater.call(); Test.stopTest(); }
    @IsTest static void byTrigger() { Test.startTest(); insert new JobRow__c(Name = 'a'); Test.stopTest(); System.assert(false, 'ROWS\nseen: ' + seen()); }
    @IsTest static void byTriggerLoud() { JobLater.loud = true; Test.startTest(); insert new JobRow__c(Name = 'a'); Test.stopTest(); }
    @IsTest static void byQueueable() { Test.startTest(); System.enqueueJob(new JobLaterQueue()); Test.stopTest(); System.assert(false, 'ROWS\nseen: ' + seen()); }
    @IsTest static void byQueueableLoud() { JobLater.loud = true; Test.startTest(); System.enqueueJob(new JobLaterQueue()); Test.stopTest(); }
    @IsTest static void bySchedule() { Test.startTest(); System.schedule('job later', '0 0 0 1 1 ? 2099', new JobLaterSchedule()); Test.stopTest(); System.assert(false, 'ROWS\nseen: ' + seen()); }
    @IsTest static void byScheduleLoud() { JobLater.loud = true; Test.startTest(); System.schedule('job later', '0 0 0 1 1 ? 2099', new JobLaterSchedule()); Test.stopTest(); }
    @IsTest static void byBatch() { insert new Account(Name = 'one'); Test.startTest(); Database.executeBatch(new JobLaterBatch()); Test.stopTest(); System.assert(false, 'ROWS\nseen: ' + seen()); }
    @IsTest static void byBatchLoud() { insert new Account(Name = 'one'); JobLater.loud = true; Test.startTest(); Database.executeBatch(new JobLaterBatch()); Test.stopTest(); }
    @IsTest static void bySameUser() { Test.startTest(); System.runAs(new User(Id = UserInfo.getUserId())) { JobLater.call(); } Test.stopTest(); System.assert(false, 'ROWS\nseen: ' + seen()); }
    @IsTest static void bySameUserLoud() { JobLater.loud = true; Test.startTest(); System.runAs(new User(Id = UserInfo.getUserId())) { JobLater.call(); } Test.stopTest(); }
    @IsTest static void byOtherUser() { Test.startTest(); System.runAs(other()) { JobLater.call(); } Test.stopTest(); System.assert(false, 'ROWS\nseen: ' + seen()); }
    @IsTest static void byOtherUserLoud() { JobLater.loud = true; Test.startTest(); System.runAs(other()) { JobLater.call(); } Test.stopTest(); }
    @IsTest static void noStopTest() { JobLater.loud = true; JobLater.call(); }
    @IsTest static void noStopTestTrigger() { JobLater.loud = true; insert new JobRow__c(Name = 'a'); }
    @IsTest static void noStopTestQueueable() { JobLater.loud = true; System.enqueueJob(new JobLaterQueue()); }
}

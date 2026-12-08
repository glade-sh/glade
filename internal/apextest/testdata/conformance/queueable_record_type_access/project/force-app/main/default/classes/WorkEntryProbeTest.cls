@IsTest private class WorkEntryProbeTest {
    @IsTest static void capture() {
        Id original = UserInfo.getUserId();
        Profile p = [SELECT Id FROM Profile WHERE Name='Standard User' LIMIT 1];
        User u = new User(ProfileId=p.Id, LastName='Probe', Alias='rtprobe',
            Email='probe@example.invalid', Username='workentry.' + String.valueOf(DateTime.now().getTime()) + '@example.invalid',
            TimeZoneSidKey='America/Los_Angeles', LocaleSidKey='en_US',
            EmailEncodingKey='UTF-8', LanguageLocaleKey='en_US');
        insert u;
        List<String> rows = new List<String>();
        System.runAs(u) {
            System.assertEquals(u.Id, UserInfo.getUserId());
            Test.startTest();
            for (String kind : new List<String>{'SampleOpen','SampleRestricted','omitted'}) {
                rows.add(WorkEntryProbe.observe('inline', kind, u.Id, original));
                System.enqueueJob(new WorkEntryProbe(kind, u.Id, original));
            }
            Test.stopTest();
            List<Account> audits = [SELECT Description FROM Account WHERE Name='Work Entry Audit'];
            System.assertEquals(3, audits.size(), 'audit count');
            for (Account audit : audits) {
                rows.add(audit.Description);
            }
        }
        rows.sort();
        for (String row : rows) System.debug(LoggingLevel.ERROR, 'WORKENTRY_ROW|' + row);
    }
}

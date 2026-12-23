@IsTest(SeeAllData=false)
private without sharing class FutureTaskKeys {
    @IsTest static void inspectResult() {
        Account a = new Account(Name = 'Sample', Phone = '555-0100');
        insert as system a;
        Task t = new Task(Subject = 'Sample', WhatId = a.Id);
        insert as system t;
        Id tid = t.Id;
        Test.startTest();
        inspectLater(tid);
        Test.stopTest();
    }

    @future
    private static void inspectLater(Id tid) {
        SObject row = Database.query('SELECT Id, TYPEOF What WHEN Account THEN Phone END FROM Task WHERE Id = :tid WITH SYSTEM_MODE')[0];
        String keys = String.join(new List<String>(row.getPopulatedFieldsAsMap().keySet()), ',');
        System.assertEquals('Id,WhatId,What', keys);
    }
}

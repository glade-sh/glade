@IsTest(SeeAllData=false)
private without sharing class TaskKeys {
    @IsTest static void inspectOrder() {
        Account a = new Account(Name = 'Projection', Phone = '555-0100');
        insert as system a;
        Task t = new Task(Subject = 'Order', WhatId = a.Id);
        insert as system t;
        Id tid = t.Id;
        SObject row = Database.query(
            'SELECT Id, TYPEOF What WHEN Account THEN Phone END FROM Task WHERE Id = :tid WITH SYSTEM_MODE'
        )[0];
        String outerKeys = String.join(new List<String>(row.getPopulatedFieldsAsMap().keySet()), ',');
        SObject target = row.getSObject('What');
        String innerKeys = String.join(new List<String>(target.getPopulatedFieldsAsMap().keySet()), ',');
        System.assertEquals('Id,WhatId,What|Id,Phone', outerKeys + '|' + innerKeys);
    }
}

@IsTest(SeeAllData=false)
private without sharing class CustomNumber {
    @IsTest static void inspectOrder() {
        Account a = new Account(Name = 'Projection', Callback__c = '555-0100');
        insert as system a;
        Task t = new Task(Subject = 'Order', WhatId = a.Id);
        insert as system t;
        Id tid = t.Id;
        SObject row = Database.query(
            'SELECT Id, TYPEOF What WHEN Account THEN Callback__c END FROM Task WHERE Id = :tid WITH SYSTEM_MODE'
        )[0];
        JSONParser parser = JSON.createParser(JSON.serialize(row.getPopulatedFieldsAsMap()));
        List<String> names = new List<String>();
        parser.nextToken();
        while (parser.nextToken() == JSONToken.FIELD_NAME) {
            names.add(parser.getText());
            if (parser.nextToken() == JSONToken.START_OBJECT) {
                parser.skipChildren();
            }
        }
        System.assertEquals('What,WhatId,Id', String.join(names, ','));
    }
}

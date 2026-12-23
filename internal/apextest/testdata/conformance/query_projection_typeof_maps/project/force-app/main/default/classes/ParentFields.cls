@IsTest(SeeAllData=false)
private without sharing class ParentFields {
    @IsTest static void inspectOrder() {
        Account a = new Account(Name = 'Projection', Phone = '555-0100');
        insert as system a;
        Task t = new Task(Subject = 'Order', WhatId = a.Id);
        insert as system t;
        Id tid = t.Id;
        SObject row = Database.query(
            'SELECT Id, TYPEOF What WHEN Account THEN Phone END FROM Task WHERE Id = :tid WITH SYSTEM_MODE'
        )[0];
        SObject target = row.getSObject('What');
        JSONParser parser = JSON.createParser(JSON.serialize(target.getPopulatedFieldsAsMap()));
        List<String> names = new List<String>();
        parser.nextToken();
        while (parser.nextToken() == JSONToken.FIELD_NAME) {
            names.add(parser.getText());
            if (parser.nextToken() == JSONToken.START_OBJECT) {
                parser.skipChildren();
            }
        }
        System.assertEquals('Phone,Id', String.join(names, ','));
    }
}

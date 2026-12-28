@IsTest
private class ParentViewTest {
    @IsTest static void parents() {
        Account a = new Account(Name='A', Industry='Energy');
        insert a;
        Contact c = new Contact(LastName='C', AccountId=a.Id);
        insert c;
        Task t = new Task(Subject='sample', WhoId=c.Id, WhatId=a.Id);
        insert t;
        Id taskId = t.Id;
        List<String> answers = new List<String>();
        for (String field : new List<String>{'What.Id', 'What.Name', 'What.Type', 'What.Id, What.Type, What.Name', 'What.Industry', 'Who.LastName', 'Owner.Name', 'CreatedBy.Name', 'TYPEOF What WHEN Account THEN Industry END'}) {
            try {
                SObject row = Database.query('SELECT ' + field + ' FROM Task WHERE Id = :taskId');
                SObject parent = row.getSObject(field.startsWith('TYPEOF') ? 'What' : field.substringBefore('.'));
                answers.add(field + ' ' + parent.getSObjectType());
            } catch (Exception e) {
                answers.add(field + ' ' + e.getTypeName() + ' ' + e.getMessage().substringBefore('. If'));
            }
        }
        System.assert(false, 'OBS|' + String.join(answers, ' / '));
    }
}

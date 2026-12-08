Savepoint original = Database.setSavepoint();
Account wrongParent = new Account(Name='Wrong parent for email');
insert wrongParent;
Contact wrongType = new Contact(LastName='Wrong type for email');
insert wrongType;
Case validParent = new Case(Subject='Email parent control', Origin='Web', Status='New');
insert validParent;
String longAddress = 'recipient@' + 'aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa.' +
    'bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb.' +
    'ccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccc.' +
    'ddddddddddddddddddddddddddddddddddddddddddddddddddddddddddddd';
List<String> observations = new List<String>();
for (Id invalidParent : new Id[]{wrongParent.Id,wrongType.Id}) {
    String kind = invalidParent==wrongParent.Id ? 'Account' : 'Contact';
    for (Integer badSlot : new Integer[]{0,1}) {
        List<EmailMessage> batch = new List<EmailMessage>();
        List<String> subjects = new List<String>();
        for (Integer i=0;i<3;i++) {
            String subject='Tx parent '+kind+badSlot+i;
            subjects.add(subject);
            batch.add(new EmailMessage(Subject=subject,Status='3',ParentId=i==0?invalidParent:validParent.Id,
                ToAddress=i==badSlot?longAddress:'valid@example.invalid'));
        }
        Integer before = [SELECT COUNT() FROM EmailMessageRelation];
        Database.SaveResult[] saved = Database.insert(batch,false);
        Set<String> stored = new Set<String>();
        for (EmailMessage m : [SELECT Subject FROM EmailMessage WHERE Subject IN :subjects]) stored.add(m.Subject);
        List<String> rows = new List<String>();
        for (Integer i=0;i<3;i++) rows.add((saved[i].isSuccess() ? 'ok' : String.valueOf(saved[i].getErrors()[0].getStatusCode()))+'-'+stored.contains(subjects[i]));
        observations.add(kind+badSlot+'='+String.join(rows,'+')+'/'+([SELECT COUNT() FROM EmailMessageRelation]-before));
    }
}
System.debug('PARENT|' + String.join(observations,','));
Database.rollback(original);

Contact good = new Contact(LastName='Recipient', Email='tx@example.invalid');
Contact gone = new Contact(LastName='Deleted', Email='gone@example.invalid');
insert new List<Contact>{good,gone};
delete gone;
Map<String,Object> obs = new Map<String,Object>();
for (String shape : new List<String>{'valid','missing','deleted'}) {
    String sub = 'tx-'+shape;
    EmailMessage m = new EmailMessage(Subject=sub,FromAddress='from@example.invalid',ToAddress=good.Email,Status='3');
    List<String> values = new List<String>{String.valueOf(good.Id)};
    if (shape=='missing') values.add('003000000000001');
    if (shape=='deleted') values.add(String.valueOf(gone.Id));
    m.ToIds = values;
    Database.SaveResult s = Database.insert(m,false);
    List<EmailMessage> msgs = [SELECT Id FROM EmailMessage WHERE Subject=:sub];
    obs.put(shape,new List<Object>{s.isSuccess()?'OK':String.valueOf(s.getErrors()[0].getStatusCode()),msgs.size(),[SELECT COUNT() FROM EmailMessageRelation WHERE EmailMessageId IN :msgs AND RelationType='ToAddress']});
}

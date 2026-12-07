Contact good=new Contact(LastName='Shape',Email='tx-shape@example.invalid');
Contact other=new Contact(LastName='Other',Email='tx-other@example.invalid');
insert new List<Contact>{good,other};
EmailMessage m=new EmailMessage(Subject='mixed versions',ToAddress=good.Email,ToIds=new String[]{String.valueOf(good.Id)},Status='3',FromAddress='from@example.invalid');
Map<String,Object> obs=EmailTxProbe68.shapes(good,other);
obs.put('cross',EmailTxProbe68.versionMatrix(m));
insert new Account(Name='trigger emailtx');
obs.put('trigger',EmailTxProbe68.triggerResult);

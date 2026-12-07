Contact good=new Contact(LastName='Link',Email='link@example.invalid');
insert good;
EmailMessage first=new EmailMessage(Subject='first',ToAddress=good.Email,Status='3',FromAddress='from@example.invalid');
EmailMessage second=first.clone();
second.Subject='second';
insert new List<EmailMessage>{first,second};
Map<String,Object> obs=new Map<String,Object>();
EmailMessageRelation link=new EmailMessageRelation(EmailMessageId=second.Id,RelationId=good.Id,RelationType='ToAddress');
Database.SaveResult result=Database.insert(link,false);
obs.put('link',result.isSuccess()?'OK':String.valueOf(result.getErrors()[0].getStatusCode()));
for(EmailMessage m:new List<EmailMessage>{first,second}){
   List<EmailMessageRelation> rows=[SELECT RelationId,RelationAddress FROM EmailMessageRelation WHERE EmailMessageId=:m.Id AND RelationType='ToAddress'];
   obs.put(m.Subject,new List<Object>{rows.size(),rows[0].RelationId==good.Id,rows[0].RelationAddress==good.Email});
}

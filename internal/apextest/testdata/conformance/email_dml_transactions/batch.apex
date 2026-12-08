Case p1=new Case(Subject='Parent one',Origin='Email',Status='New');
Case p2=p1.clone(); insert new List<Case>{p1,p2};
String lg='recipient@'+'a'.repeat(61)+'.'+'b'.repeat(61)+'.'+'c'.repeat(61)+'.'+'d'.repeat(61);
Map<String,Object> obs=new Map<String,Object>();
for(String test:new List<String>{'none','same','different','first','last','blank','singleton','successive','all'}) {
   List<EmailMessage> batch=new List<EmailMessage>();
   String key='batch-'+test;
   for(Integer i=0;i<(test=='singleton'?1:3);i++){
       Boolean invalid=i==(test=='first'||test=='singleton'?0:test=='last'?2:1);
       EmailMessage m=new EmailMessage(Subject=key,Status='3',FromAddress='from@example.invalid');
       if (invalid) m.ToAddress='recipient@example.invalid;'+lg;
       else if (test!='blank') m.ToAddress='recipient'+i+'@example.invalid';
       if(test=='same'||test=='different')m.ParentId=i==1||test=='same'?p1.Id:p2.Id;
       batch.add(m);
   }
   List<String> states=new List<String>();
   if(test=='successive'){
       for(EmailMessage m:batch){
           Database.SaveResult sr=Database.insert(m,false);
           states.add(sr.isSuccess()?'OK':String.valueOf(sr.getErrors()[0].getStatusCode()));
       }
   } else if(test=='all') {
       try{Database.insert(batch,true);states.add('OK');}
       catch(DmlException e){for(Integer i=0;i<e.getNumDml();i++)states.add(e.getDmlIndex(i)+' '+String.valueOf(e.getDmlStatusCode(i)));}
   } else for(Database.SaveResult sr:Database.insert(batch,false))states.add(sr.isSuccess()?'OK':String.valueOf(sr.getErrors()[0].getStatusCode()));
   List<EmailMessage> stored=[SELECT Id FROM EmailMessage WHERE Subject=:key];
   obs.put(test,new List<Object>{states,stored.size(),[SELECT COUNT() FROM EmailMessageRelation WHERE EmailMessageId IN :stored AND RelationType='ToAddress']});
}

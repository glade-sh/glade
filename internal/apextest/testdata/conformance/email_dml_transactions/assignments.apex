Contact good=new Contact(LastName='Shape',Email='shape@example.invalid');
insert good;
Map<String,Object> obs=new Map<String,Object>();
for(String style:new List<String>{'strings','ids','objects','null','blank','validBlank'}) {
    EmailMessage m=new EmailMessage(Subject='assignment',ToAddress=good.Email,Status='3',FromAddress='from@example.invalid');
    try {
        if(style=='strings')m.put('ToIds',new List<String>{String.valueOf(good.Id)});
        if(style=='ids')m.put('ToIds',new List<Id>{good.Id});
        if(style=='objects')m.put('ToIds',new List<Object>{String.valueOf(good.Id)});
        if(style=='null')m.put('ToIds',null);
        if(style=='blank')m.ToIds=new List<String>{''};
        if(style=='validBlank')m.ToIds=new List<String>{String.valueOf(good.Id),''};
        Database.SaveResult sr=Database.insert(m,false);
        obs.put(style,new List<Object>{sr.isSuccess()?'OK':String.valueOf(sr.getErrors()[0].getStatusCode()),[SELECT COUNT() FROM EmailMessageRelation WHERE EmailMessageId=:m.Id AND RelationType='ToAddress']});
    } catch(Exception e){obs.put(style,new List<Object>{e.getTypeName(),e.getMessage()});}
}

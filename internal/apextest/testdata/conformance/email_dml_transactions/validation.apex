Map<String,Object> obs=new Map<String,Object>();
String lg='recipient@'+'a'.repeat(61)+'.'+'b'.repeat(61)+'.'+'c'.repeat(61)+'.'+'d'.repeat(61);
for(String style:new List<String>{'parent','subject','subjectLong','subjectParent','parentLong','subjectFirst'}) {
    String key='validation-'+style;
    EmailMessage good=new EmailMessage(Subject=key,Status='3',ToAddress='good@example.invalid');
    EmailMessage p=good.clone();p.ParentId='500000000000001';
    EmailMessage sub=good.clone();sub.Subject='x'.repeat(3001);
    EmailMessage rel=good.clone();rel.ToAddress=lg;
    List<EmailMessage> rows=new List<EmailMessage>{good};
    if(style=='subjectFirst')rows.add(sub);
    if(style=='parent'||style=='subjectParent'||style=='parentLong'||style=='subjectFirst')rows.add(p);
    if(style=='subject'||style=='subjectLong'||style=='subjectParent')rows.add(sub);
    if(style=='parentLong'||style=='subjectLong')rows.add(rel);
    List<Object> statuses=new List<Object>();
    for(Database.SaveResult s:Database.insert(rows,false)){
        if(s.isSuccess())statuses.add(new List<String>{'OK'});
        else{
          Database.Error e=s.getErrors()[0];
          statuses.add(new List<Object>{String.valueOf(e.getStatusCode()),e.getFields(),e.getStatusCode()==StatusCode.INVALID_CROSS_REFERENCE_KEY?e.getMessage().replace('500000000000001AAA','<id>').replace('500000000000001','<id>'):null});
        }
    }
    obs.put(style,statuses);
}

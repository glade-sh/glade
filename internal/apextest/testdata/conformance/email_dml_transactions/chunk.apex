Map<String,Object> obs=new Map<String,Object>();
String lg='recipient@'+'a'.repeat(61)+'.'+'b'.repeat(61)+'.'+'c'.repeat(61)+'.'+'d'.repeat(61);
for(String style:new List<String>{'separated','adjacent','before200','after200','mid200','invalid'}) {
    List<SObject> batch=new List<SObject>();
    String key='chunk-'+style;
    EmailMessage good=new EmailMessage(Subject=key,Status='3',ToAddress='good@example.invalid');
    EmailMessage bad=good.clone(); bad.ToAddress=lg;
    if(style=='separated'||style=='adjacent') {
        batch.add(new Account(Name=key));
        batch.add(good);
        if(style=='separated')batch.add(new Account(Name=key));
        batch.add(bad);
        batch.add(new Account(Name=key));
        batch.add(good.clone());
    } else if(style=='invalid'){
        EmailMessage handled=good.clone(); handled.Subject='x'.repeat(256);
        EmailMessage invalid=good.clone(); invalid.ParentId='500000000000001';
        batch.add(good);batch.add(bad);batch.add(handled);batch.add(invalid);
    }else{
        for(Integer i=0;i<201;i++)batch.add((i==(style=='before200'? 199 : style=='mid200'? 11 : 200)?bad:good).clone());
    }
    Database.SaveResult[] results=Database.insert(batch,false);
    List<String> ranges=new List<String>();
    String last=''; Integer count=0;
    for(Database.SaveResult s:results){
        String status=s.isSuccess()?'OK':String.valueOf(s.getErrors()[0].getStatusCode());
        if(status!=last){if(count>0)ranges.add(last+' '+count); last=status; count=0;}
        count++;
    }
    ranges.add(last+' '+count);
    obs.put(style,ranges);
}

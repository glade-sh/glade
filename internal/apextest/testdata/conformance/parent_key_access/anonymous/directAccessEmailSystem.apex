Contact p=new Contact(LastName='Parent');
p.put('Email','parent@example.invalid');
ParentKeySeed.save(new List<SObject>{p});
String answer='';
for(String op:new List<String>{'insert','update','upsert'}){
    for(String mode:new List<String>{'system'}){
        Contact c=new Contact(LastName=op+mode);
        if(op=='update') ParentKeySeed.save(new List<SObject>{c});
        Contact stub=new Contact();
        stub.put('Email','parent@example.invalid');
        c.ReportsTo=stub;
        String result='OK';
        try {
            if(op=='insert'){
                if(mode=='default') insert c;
                else if(mode=='system') ParentKeySeed.save(new List<SObject>{c});
                else if(mode=='user') insert as user c;
                else {
                    Database.SaveResult r=Database.insert(c,false,AccessLevel.USER_MODE);
                    if(!r.isSuccess()) result=String.valueOf(r.getErrors()[0].getStatusCode());
                }
            }
            else if(op=='update'){
                if(mode=='default') update c;
                else if(mode=='system') update as system c;
                else if(mode=='user') update as user c;
                else {
                    Database.SaveResult r=Database.update(c,false,AccessLevel.USER_MODE);
                    if(!r.isSuccess()) result=String.valueOf(r.getErrors()[0].getStatusCode());
                }
            }
            else if(op=='upsert'){
                if(mode=='default') upsert c;
                else if(mode=='system') upsert as system c;
                else if(mode=='user') upsert as user c;
                else {
                    Database.UpsertResult r=Database.upsert(c,false,AccessLevel.USER_MODE);
                    if(!r.isSuccess()) result=String.valueOf(r.getErrors()[0].getStatusCode());
                }
            }
        } catch(DmlException e) { result=String.valueOf(e.getDmlStatusCode(0)); }
        catch(Exception e) { result=e.getTypeName(); }
        List<Contact> found=[SELECT ReportsToId FROM Contact WHERE Id=:c.Id];
        answer+=op+'/'+mode+'='+result+'/'+(found.isEmpty()?'absent':found[0].ReportsToId==p.Id?'linked':found[0].ReportsToId==null?'empty':'other')+'|';
    }
}
System.assert(false,answer);

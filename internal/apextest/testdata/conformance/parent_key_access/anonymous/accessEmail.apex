Contact p=new Contact(LastName='Parent');
p.put('Email','parent@example.invalid');
insert as system p;
String answer='';
for(String op:new List<String>{'insert','update','upsert'}){
    for(String mode:new List<String>{'default','system','user','dbSystem','dbUser'}){
        Contact c=new Contact(LastName=op+mode);
        if(op=='update') insert as system c;
        Contact stub=new Contact();
        stub.put('Email','parent@example.invalid');
        c.ReportsTo=stub;
        String result='OK';
        try {
            if(op=='insert'){
                if(mode=='default') insert c;
                else if(mode=='system') insert as system c;
                else if(mode=='user') insert as user c;
                else {
                    Database.SaveResult r=Database.insert(c,false,mode=='dbSystem'?AccessLevel.SYSTEM_MODE:AccessLevel.USER_MODE);
                    if(!r.isSuccess()) result=String.valueOf(r.getErrors()[0].getStatusCode());
                }
            }
            else if(op=='update'){
                if(mode=='default') update c;
                else if(mode=='system') update as system c;
                else if(mode=='user') update as user c;
                else {
                    Database.SaveResult r=Database.update(c,false,mode=='dbSystem'?AccessLevel.SYSTEM_MODE:AccessLevel.USER_MODE);
                    if(!r.isSuccess()) result=String.valueOf(r.getErrors()[0].getStatusCode());
                }
            }
            else if(op=='upsert'){
                if(mode=='default') upsert c;
                else if(mode=='system') upsert as system c;
                else if(mode=='user') upsert as user c;
                else {
                    Database.UpsertResult r=Database.upsert(c,false,mode=='dbSystem'?AccessLevel.SYSTEM_MODE:AccessLevel.USER_MODE);
                    if(!r.isSuccess()) result=String.valueOf(r.getErrors()[0].getStatusCode());
                }
            }
        } catch(DmlException e) { result=String.valueOf(e.getDmlStatusCode(0)); }
        catch(Exception e) { result=e.getTypeName(); }
        List<Contact> found=[SELECT ReportsToId FROM Contact WHERE Id=:c.Id WITH SYSTEM_MODE];
        answer+=op+'/'+mode+'='+result+'/'+(found.isEmpty()?'absent':found[0].ReportsToId==p.Id?'linked':found[0].ReportsToId==null?'empty':'other')+'|';
    }
}
System.assert(false,answer);

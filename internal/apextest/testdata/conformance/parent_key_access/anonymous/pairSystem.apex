String answer='';
for(String scenario:new List<String>{'first','last','bothValid','distinct'}){
    for(Boolean partial:new List<Boolean>{true,false}){
        String token=scenario+String.valueOf(partial);
        Contact a=new Contact(LastName='Left'+token);
        Contact b=new Contact(LastName='Right'+token);
        a.put('ChildKey__c',token);
        b.put('ChildKey__c',scenario=='distinct'?token+'B':token);
        Account stub=new Account();
        stub.put('SingleKey__c','missing');
        if(scenario=='first' || scenario=='distinct') a.Account=stub;
        if(scenario=='last') b.Account=stub;
        List<Contact> pair=new List<Contact>{a,b};
        answer+=token+'=';
        try {
            if(partial){
                for(Database.UpsertResult r:Database.upsert(pair,Schema.SObjectType.Contact.fields.getMap().get('ChildKey__c'),false,AccessLevel.SYSTEM_MODE)){
                    answer+=r.isSuccess()?'OK,':String.valueOf(r.getErrors()[0].getStatusCode())+',';
                }
            } else {
                upsert as system pair ChildKey__c;
                answer+='OK';
            }
        } catch(DmlException e){
            for(Integer i=0;i<e.getNumDml();i++) answer+=e.getDmlIndex(i)+'/'+e.getDmlStatusCode(i)+',';
        } catch(Exception e){ answer+=e.getTypeName(); }
        Set<String> names=new Set<String>{a.LastName,b.LastName};
        answer+='stored='+[SELECT count() FROM Contact WHERE LastName IN :names WITH SYSTEM_MODE]+'|';
    }
}
System.assert(false,answer);

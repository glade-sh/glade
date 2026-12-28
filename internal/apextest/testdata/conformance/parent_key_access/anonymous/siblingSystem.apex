String answer='';
for(String scenario:new List<String>{'two','one','changed','none'}){
    Account a=new Account(Name='A'+scenario);
    Account b=new Account(Name='B'+scenario);
    Account c=new Account(Name='C'+scenario);
    if(scenario=='two' || scenario=='one') a.put('SharedKey__c',scenario);
    if(scenario=='two' || scenario=='changed') b.put('SharedKey__c',scenario);
    insert as system new List<Account>{a,b,c};
    Account stub=new Account();
    stub.put('SharedKey__c',scenario);
    Account leftRow=new Account(Id=a.Id);
    leftRow.put('SharedKey__c',scenario);
    Account rightRow=new Account(Id=c.Id,Parent=stub);
    answer+=scenario+'=';
    try {
        update as system new List<Account>{leftRow,rightRow};
        answer+='OK';
    } catch(DmlException e){ answer+=e.getDmlIndex(0)+'/'+e.getDmlStatusCode(0); }
    catch(Exception e){ answer+=e.getTypeName(); }
    Account child=[SELECT ParentId FROM Account WHERE Id=:c.Id WITH SYSTEM_MODE];
    answer+='/'+(child.ParentId==null?'empty':child.ParentId==a.Id?'a':child.ParentId==b.Id?'b':'other')+'|';
}
System.assert(false,answer);

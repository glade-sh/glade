String answer = '';
for (Boolean first : new List<Boolean>{true,false}) {
    for (Boolean valid : new List<Boolean>{true,false}) {
        String k = 'key'+first+valid;
        Account c = new Account(Name='Child');
        ParentSeed.save(c);
        Account p = new Account(Name=valid ? 'Parent' : null, LinkKey__c=k);
        Account u = new Account(Id=c.Id, Parent=new Account(LinkKey__c=k));
        List<Account> rows = first ? new List<Account>{p,u} : new List<Account>{u,p};
        answer += first+'/'+valid+'=';
        for (Database.UpsertResult res : Database.upsert(rows,Account.LinkKey__c,false)) {
            answer += (res.isSuccess() ? 'OK' : String.valueOf(res.getErrors()[0].getStatusCode()))+',';
        }
        Account stored = [SELECT ParentId FROM Account WHERE Id=:c.Id];
        answer += (stored.ParentId==null ? 'empty' : stored.ParentId==p.Id ? 'linked' : 'other')+'|';
    }
}
System.assert(false,answer);

String answer = '';
for (Boolean first : new List<Boolean>{true,false}) {
    for (Boolean valid : new List<Boolean>{true,false}) {
        String k = 'key'+first+valid;
        Contact c = new Contact(LastName='Child');
        ParentSeed.save(c);
        Contact p = new Contact(LastName=valid ? 'Parent' : null, LinkKey__c=k);
        Contact u = new Contact(Id=c.Id, ReportsTo=new Contact(LinkKey__c=k));
        List<Contact> rows = first ? new List<Contact>{p,u} : new List<Contact>{u,p};
        answer += first+'/'+valid+'=';
        for (Database.UpsertResult res : Database.upsert(rows,Contact.LinkKey__c,false)) {
            answer += (res.isSuccess() ? 'OK' : String.valueOf(res.getErrors()[0].getStatusCode()))+',';
        }
        Contact stored = [SELECT ReportsToId FROM Contact WHERE Id=:c.Id];
        answer += (stored.ReportsToId==null ? 'empty' : stored.ReportsToId==p.Id ? 'linked' : 'other')+'|';
    }
}
System.assert(false,answer);

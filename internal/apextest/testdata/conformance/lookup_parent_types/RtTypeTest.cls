@IsTest
private class RtTypeTest {
    static List<String> out = new List<String>();
    static String limitsNow() { return Limits.getQueries() + '/' + Limits.getDmlStatements() + '/' + Limits.getDmlRows(); }
    static Integer q0; static Integer s0; static Integer r0;
    static void mark() { q0 = Limits.getQueries(); s0 = Limits.getDmlStatements(); r0 = Limits.getDmlRows(); }
    static String used() { return 'queries=' + (Limits.getQueries() - q0) + ' statements=' + (Limits.getDmlStatements() - s0) + ' rows=' + (Limits.getDmlRows() - r0); }
    static String note(Map<String, Integer> m) { List<String> l = new List<String>(); for (String k : m.keySet()) l.add(k + ' x' + m.get(k)); return String.join(l, ' ; '); }
    static void put(Map<String, Integer> m, String k) { m.put(k, (m.containsKey(k) ? m.get(k) : 0) + 1); }
    static String err(Database.Error e) { return e.getStatusCode().name() + ' ' + e.getMessage() + ' ' + e.getFields(); }

    static String look(SObject r, String rel) {
        SObject p = r.getSObject(rel); if (p == null) return 'null';
        String j = JSON.serialize(p); String type = j.substringBetween('"type":"', '"');
        return 'type=' + p.getSObjectType() + ' json=' + type + (p instanceof User ? ' isUser' : '') + (p instanceof Group ? ' isGroup' : '') + (p instanceof Contact ? ' isContact' : '') + (p instanceof Account ? ' isAccount' : '') + ' outer=' + JSON.serialize(r).substringAfter('"' + rel + '":').left(60).replaceAll('[a-zA-Z0-9]{18}', 'X');
    }
    static void ask(String obj, String rel, String fields, String cond) {
        String line = obj + '.' + rel + ' [' + fields + ']: ';
        try { List<SObject> l = Database.query('SELECT ' + fields + ' FROM ' + obj + (cond == null ? '' : ' WHERE ' + cond) + ' LIMIT 1'); line += l.isEmpty() ? 'no row' : look(l[0], rel); } catch (Exception e) { line += e.getTypeName() + ' ' + e.getMessage(); }
        out.add(line);
    }
    static void done() { System.assert(false, 'OBS ' + String.join(out, '\n')); }
    static Group queue;
    static void makeQueue() { System.runAs(new User(Id = UserInfo.getUserId())) { queue = new Group(Name = 'Q', Type = 'Queue'); insert queue; insert new List<QueueSobject>{ new QueueSobject(QueueId = queue.Id, SobjectType = 'Case'), new QueueSobject(QueueId = queue.Id, SobjectType = 'Lead'), new QueueSobject(QueueId = queue.Id, SobjectType = 'RtObj__c') }; } }
    static void owners(Boolean q) {
        if (q) makeQueue(); Id o = q ? queue.Id : UserInfo.getUserId();
        insert new Case(Subject = 's', OwnerId = o); insert new Lead(LastName = 'l', Company = 'c', OwnerId = o); insert new RtObj__c(Name = 'r', OwnerId = o);
        for (String s : new List<String>{ 'Case', 'Lead', 'RtObj__c' }) { ask(s, 'Owner', 'Owner.Name', null); ask(s, 'Owner', 'Owner.Id', null); ask(s, 'Owner', 'Owner.Type', null); ask(s, 'Owner', 'TYPEOF Owner WHEN User THEN Name, Alias WHEN Group THEN Name END', null); }
        Case c = [SELECT Owner.Name FROM Case LIMIT 1]; out.add('typed Case.Owner.getSObjectType()=' + c.Owner.getSObjectType()); Lead l = [SELECT Owner.Name FROM Lead LIMIT 1]; out.add('typed Lead.Owner.getSObjectType()=' + l.Owner.getSObjectType()); RtObj__c r = [SELECT Owner.Name FROM RtObj__c LIMIT 1]; out.add('typed RtObj__c.Owner.getSObjectType()=' + r.Owner.getSObjectType());
        out.add('whole Case ' + JSON.serialize(c).replaceAll('[a-zA-Z0-9]{18}', 'X')); done();
    }
    @IsTest static void ownerUser() { owners(false); }
    @IsTest static void ownerQueue() { owners(true); }
    @IsTest static void ownerSingle() {
        Account a = new Account(Name = 'a'); insert a; Opportunity o = new Opportunity(Name = 'o', StageName = 'Prospecting', CloseDate = Date.today()); insert o; insert new Task(Subject = 't', WhatId = a.Id); insert new Event(Subject = 'e', WhatId = o.Id, DurationInMinutes = 5, ActivityDateTime = Datetime.now()); insert new Contact(LastName = 'c', AccountId = a.Id); insert new Campaign(Name = 'c');
        for (String s : new List<String>{ 'Account', 'Opportunity', 'Contact', 'Task', 'Event', 'Campaign' }) { ask(s, 'Owner', 'Owner.Name', null); }
        for (String s : new List<String>{ 'Account', 'Task' }) for (String rel : new List<String>{ 'CreatedBy', 'LastModifiedBy' }) ask(s, rel, rel + '.Name', null); done();
    }
    @IsTest static void parents() {
        Account a = new Account(Name = 'a'); insert a; insert new Account(Name = 'child', ParentId = a.Id); Contact b = new Contact(LastName = 'boss'); insert b; Contact c = new Contact(LastName = 'c', AccountId = a.Id, ReportsToId = b.Id, Email = 'c@example.com'); insert c;
        Opportunity o = new Opportunity(Name = 'o', StageName = 'Prospecting', CloseDate = Date.today(), AccountId = a.Id); try { o.put('ContactId', c.Id); } catch (Exception e) { out.add('put ContactId ' + e.getMessage()); } insert o;
        Case k = new Case(Subject = 'k', ContactId = c.Id, AccountId = a.Id); insert k; insert new Asset(Name = 'x', ContactId = c.Id, AccountId = a.Id); Campaign m = new Campaign(Name = 'm', IsActive = true); insert m; insert new CampaignMember(CampaignId = m.Id, ContactId = c.Id);
        Contract t = new Contract(AccountId = a.Id, CustomerSignedId = c.Id); insert t; insert new RtObj__c(Name = 'r', Acc__c = a.Id, Con__c = c.Id);
        try { insert new OpportunityContactRole(OpportunityId = o.Id, ContactId = b.Id, Role = 'Other'); } catch (Exception e) { out.add('ocr ' + e.getMessage()); }
        try { insert new CaseContactRole(CasesId = k.Id, ContactId = b.Id, Role = 'Other'); } catch (Exception e) { out.add('ccr ' + e.getMessage()); }
        try { insert new AccountContactRole(AccountId = a.Id, ContactId = b.Id, Role = 'Other'); } catch (Exception e) { out.add('acr ' + e.getMessage()); }
        try { insert new ContractContactRole(ContractId = t.Id, ContactId = b.Id, Role = 'Other'); } catch (Exception e) { out.add('kcr ' + e.getMessage()); }
        insert new Task(Subject = 't', WhoId = c.Id, WhatId = a.Id);
        for (String x : new List<String>{ 'Opportunity', 'Case', 'Asset', 'CampaignMember', 'OpportunityContactRole', 'CaseContactRole', 'AccountContactRole', 'ContractContactRole' }) { ask(x, 'Contact', 'Contact.Name', 'ContactId != null'); ask(x, 'Contact', 'Contact.Id, Contact.LastName', 'ContactId != null'); }
        ask('Contract', 'CustomerSigned', 'CustomerSigned.Name', null); ask('Opportunity', 'Account', 'Account.Name', null); ask('Case', 'Account', 'Account.Name', null); ask('Contact', 'Account', 'Account.Name', 'AccountId != null'); ask('Contact', 'ReportsTo', 'ReportsTo.Name', 'ReportsToId != null'); ask('Account', 'Parent', 'Parent.Name', 'ParentId != null'); ask('CampaignMember', 'Campaign', 'Campaign.Name', null);
        ask('RtObj__c', 'Acc__r', 'Acc__r.Name', null); ask('RtObj__c', 'Con__r', 'Con__r.Name', null); ask('Task', 'Who', 'Who.Name', null); ask('Task', 'What', 'What.Name', null); ask('Task', 'Account', 'Account.Name', null);
        Case w = [SELECT Contact.Name FROM Case LIMIT 1]; out.add('typed Case.Contact.getSObjectType()=' + w.Contact.getSObjectType() + ' whole ' + JSON.serialize(w).replaceAll('[a-zA-Z0-9]{18}', 'X'));
        for (String x : new List<String>{ 'Opportunity.ContactId', 'Case.ContactId', 'Asset.ContactId', 'CampaignMember.ContactId', 'OpportunityContactRole.ContactId', 'CaseContactRole.ContactId', 'AccountContactRole.ContactId', 'ContractContactRole.ContactId', 'Contract.CustomerSignedId', 'Contact.ReportsToId', 'Contact.AccountId', 'Case.OwnerId', 'Lead.OwnerId', 'RtObj__c.OwnerId', 'Account.OwnerId', 'Task.OwnerId', 'Task.WhoId', 'Task.WhatId', 'Task.AccountId' }) {
            Schema.SObjectField f = Schema.getGlobalDescribe().get(x.substringBefore('.')).getDescribe().fields.getMap().get(x.substringAfter('.')); if (f == null) { out.add('describe ' + x + ' no field'); continue; } Schema.DescribeFieldResult d = f.getDescribe();
            out.add('describe ' + x + ' relationship=' + d.getRelationshipName() + ' targets=' + d.getReferenceTo() + ' namePointing=' + d.isNamePointing());
        }
        done();
    }
}

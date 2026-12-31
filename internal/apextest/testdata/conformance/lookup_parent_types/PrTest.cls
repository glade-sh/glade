@IsTest
private class PrTest {
    static List<String> out = new List<String>();
    static String limitsNow() { return Limits.getQueries() + '/' + Limits.getDmlStatements() + '/' + Limits.getDmlRows(); }
    static Integer q0; static Integer s0; static Integer r0;
    static void mark() { q0 = Limits.getQueries(); s0 = Limits.getDmlStatements(); r0 = Limits.getDmlRows(); }
    static String used() { return 'queries=' + (Limits.getQueries() - q0) + ' statements=' + (Limits.getDmlStatements() - s0) + ' rows=' + (Limits.getDmlRows() - r0); }
    static String note(Map<String, Integer> m) { List<String> l = new List<String>(); for (String k : m.keySet()) l.add(k + ' x' + m.get(k)); return String.join(l, ' ; '); }
    static void put(Map<String, Integer> m, String k) { m.put(k, (m.containsKey(k) ? m.get(k) : 0) + 1); }
    static String err(Database.Error e) { return e.getStatusCode().name() + ' ' + e.getMessage() + ' ' + e.getFields(); }

    static void ask(String obj, String rel, String cond) { String l = obj + '.' + rel + '='; try { SObject r = Database.query('SELECT ' + rel + '.Name FROM ' + obj + (cond == null ? '' : ' WHERE ' + cond) + ' LIMIT 1'); SObject p = r.getSObject(rel); l += p == null ? 'null' : p.getSObjectType() + '/' + JSON.serialize(p).substringBetween('"type":"', '"'); } catch (Exception e) { l += e.getTypeName() + ' ' + e.getMessage().left(70); } out.add(l); }
    static void seed() {}
    @IsTest static void who() {
        Account a = new Account(Name = 'a'); insert a; Contact c = new Contact(LastName = 'c', AccountId = a.Id); insert c; Lead l = new Lead(LastName = 'l', Company = 'c'); insert l; Opportunity o = new Opportunity(Name = 'o', StageName = 'Prospecting', CloseDate = Date.today(), AccountId = a.Id); insert o;
        insert new Task(Subject = 'contact', WhoId = c.Id, WhatId = a.Id); insert new Task(Subject = 'lead', WhoId = l.Id); insert new Event(Subject = 'e', WhoId = c.Id, WhatId = o.Id, DurationInMinutes = 5, ActivityDateTime = Datetime.now());
        ask('Task', 'Who', 'Subject = \'contact\''); ask('Task', 'Who', 'Subject = \'lead\''); ask('Task', 'What', 'Subject = \'contact\''); ask('Task', 'Account', 'Subject = \'contact\''); ask('Event', 'Who', null); ask('Event', 'What', null); ask('Event', 'Account', null);
        insert new Case(Subject = 'k', ContactId = c.Id); ask('Case', 'Contact', null); insert new Asset(Name = 'x', ContactId = c.Id, AccountId = a.Id); ask('Asset', 'Contact', null); insert new OpportunityContactRole(OpportunityId = o.Id, ContactId = c.Id, Role = 'Other'); ask('OpportunityContactRole', 'Contact', null); Contract t = new Contract(AccountId = a.Id, CustomerSignedId = c.Id); insert t; ask('Contract', 'CustomerSigned', null);
        Campaign m = new Campaign(Name = 'm', IsActive = true); insert m; insert new CampaignMember(CampaignId = m.Id, ContactId = c.Id); ask('CampaignMember', 'Contact', null); ask('Opportunity', 'Contact', null); System.assert(false, 'OBS ' + String.join(out, ' ; '));
    }
    @IsTest static void person() {
        Id rt = [SELECT Id FROM RecordType WHERE SObjectType = 'Account' AND IsPersonType = true LIMIT 1].Id; Account p = new Account(LastName = 'p', RecordTypeId = rt); insert p; p = [SELECT PersonContactId, PersonContact.Name FROM Account WHERE Id = :p.Id]; out.add('Account.PersonContact=' + p.getSObject('PersonContact').getSObjectType()); Id c = p.PersonContactId;
        insert new Case(Subject = 'k', ContactId = c); ask('Case', 'Contact', null); insert new Task(Subject = 't', WhoId = c); ask('Task', 'Who', null); insert new Asset(Name = 'x', ContactId = c, AccountId = p.Id); ask('Asset', 'Contact', null); Opportunity o = new Opportunity(Name = 'o', StageName = 'Prospecting', CloseDate = Date.today()); insert o; insert new OpportunityContactRole(OpportunityId = o.Id, ContactId = c, Role = 'Other'); ask('OpportunityContactRole', 'Contact', null); System.assert(false, 'OBS ' + String.join(out, ' ; '));
    }
}

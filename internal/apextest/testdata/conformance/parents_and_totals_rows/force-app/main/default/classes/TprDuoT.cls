@IsTest
private class TprDuoT {
    static Account p; static Contact c;
    static String acc(Id i) { if (i == null) return 'null'; return p != null && i == p.Id ? 'p' : 'other'; }
    static void after() {
        TprLog.add('p.Id set ' + (p != null && p.Id != null) + ', c.Id set ' + (c.Id != null) + ', c.AccountId ' + acc(c.AccountId) + ', c.Account ' + TprLog.v(c.Account));
        List<String> a = new List<String>(); for (Account x : [SELECT Name, TprExt__c FROM Account ORDER BY Name]) a.add(x.Name + '/' + x.TprExt__c);
        List<String> k = new List<String>(); for (Contact x : [SELECT LastName, Account.Name FROM Contact]) k.add(x.LastName + '>' + (x.Account == null ? null : x.Account.Name));
        TprLog.add('stored accounts ' + a + ' contacts ' + k);
    }
    static void run(String name, String how) {
        p = new Account(Name = name, TprExt__c = 'x');
        c = new Contact(LastName = 'C', Account = new Account(TprExt__c = 'x'));
        List<SObject> l = how.startsWith('contact first') ? new List<SObject>{c, p} : new List<SObject>{p, c};
        TprLog.live = true;
        try {
            if (how.endsWith('statement')) { insert l; TprLog.add('statement ok'); }
            else { for (Database.SaveResult r : Database.insert(l, how.endsWith('allOrNone'))) TprLog.add('result ' + TprLog.errors(r)); }
        } catch (Exception e) { TprLog.fail('insert', e); }
        TprLog.live = false; after(); TprLog.done();
    }
    @IsTest static void refusedByTriggerPartial() { run('bad', 'partial'); }
    @IsTest static void refusedByTriggerAll() { run('bad', 'allOrNone'); }
    @IsTest static void refusedByTriggerStatement() { run('bad', 'statement'); }
    @IsTest static void refusedNoNamePartial() { run(null, 'partial'); }
    @IsTest static void refusedNoNameAll() { run(null, 'allOrNone'); }
    @IsTest static void acceptedPartial() { run('P', 'partial'); }
    @IsTest static void acceptedAll() { run('P', 'allOrNone'); }
    @IsTest static void acceptedStatement() { run('P', 'statement'); }
    @IsTest static void acceptedContactFirstPartial() { run('P', 'contact first partial'); }
    @IsTest static void refusedContactFirstPartial() { run('bad', 'contact first partial'); }
    @IsTest static void noSuchParent() {
        p = null; c = new Contact(LastName = 'C', Account = new Account(TprExt__c = 'x')); TprLog.live = true;
        try { for (Database.SaveResult r : Database.insert(new List<SObject>{c}, false)) TprLog.add('result ' + TprLog.errors(r)); } catch (Exception e) { TprLog.fail('insert', e); }
        TprLog.live = false; after(); TprLog.done();
    }
    @IsTest static void parentStoredBefore() {
        p = new Account(Name = 'P', TprExt__c = 'x'); insert p; c = new Contact(LastName = 'C', Account = new Account(TprExt__c = 'x')); TprLog.live = true;
        try { for (Database.SaveResult r : Database.insert(new List<SObject>{c}, false)) TprLog.add('result ' + TprLog.errors(r)); } catch (Exception e) { TprLog.fail('insert', e); }
        TprLog.live = false; after(); TprLog.done();
    }
}
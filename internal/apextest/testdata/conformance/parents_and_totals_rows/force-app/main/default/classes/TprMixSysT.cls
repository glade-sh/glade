@IsTest
private class TprMixSysT {
    static void run(String parent, Boolean allOrNone) {
        Account e = new Account(Name = 'E', TprExt__c = 'e'); insert e;
        Contact c = new Contact(LastName = 'C');
        if (parent == 'queried record') c.Account = [SELECT Id, Name, TprExt__c FROM Account WHERE Id = :e.Id];
        else if (parent == 'the saved variable') c.Account = e;
        else if (parent == 'external id only') c.Account = new Account(TprExt__c = 'e');
        else c.AccountId = e.Id;
        Account a = new Account(Name = 'A'), b = new Account(Name = 'B');
        List<SObject> l = new List<SObject>{a, c, b};
        TprLog.live = true;
        try {
            for (Database.SaveResult r : (allOrNone ? Database.insert(l, true, AccessLevel.SYSTEM_MODE) : Database.insert(l, false, AccessLevel.SYSTEM_MODE))) TprLog.add('result ' + TprLog.errors(r));
        } catch (Exception x) { TprLog.fail('insert', x); }
        TprLog.live = false;
        TprLog.add('c.AccountId is e ' + (c.AccountId == e.Id) + ', c.Account ' + TprLog.v(c.Account) + ', accounts ' + [SELECT COUNT() FROM Account] + ' contacts ' + [SELECT COUNT() FROM Contact]);
        TprLog.done();
    }
    @IsTest static void queriedRecord() { run('queried record', false); }
    @IsTest static void savedVariable() { run('the saved variable', false); }
    @IsTest static void externalIdOnly() { run('external id only', false); }
    @IsTest static void lookupFieldOnly() { run('AccountId', false); }
    @IsTest static void queriedRecordAll() { run('queried record', true); }
}
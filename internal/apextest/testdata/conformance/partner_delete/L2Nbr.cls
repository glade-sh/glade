@IsTest
private class L2Nbr {
    static List<String> out = new List<String>();
    static String mask(String s) { return s == null ? 'null' : s.replaceAll('\\b[a-zA-Z0-9]{15}([A-Z0-5]{3})?\\b', '<id>'); }
    static void results(String n, List<Object> rs) {
        List<String> r = new List<String>();
        for (Object x : rs) {
            Boolean ok; List<Database.Error> es;
            if (x instanceof Database.DeleteResult) { ok = ((Database.DeleteResult) x).isSuccess(); es = ((Database.DeleteResult) x).getErrors(); }
            else if (x instanceof Database.UndeleteResult) { ok = ((Database.UndeleteResult) x).isSuccess(); es = ((Database.UndeleteResult) x).getErrors(); }
            else { ok = ((Database.SaveResult) x).isSuccess(); es = ((Database.SaveResult) x).getErrors(); }
            r.add(ok ? 'ok' : String.valueOf(es[0].getStatusCode()) + '@' + es[0].getFields() + ':' + mask(es[0].getMessage()));
        }
        out.add(n + '=' + String.join(r, ' | '));
    }
    static void count(String n) { out.add(n + '=' + Database.query('SELECT Id FROM AccountPartner').size() + '/' + Database.query('SELECT Id FROM AccountPartner WHERE IsDeleted = true ALL ROWS').size()); }
    static List<SObject> pair(String n) {
        Account a = new Account(Name = n + 'a'), b = new Account(Name = n + 'b'); insert new List<Account>{a, b};
        SObject p = Schema.getGlobalDescribe().get('AccountPartner').newSObject();
        p.put('AccountFromId', a.Id); p.put('AccountToId', b.Id); p.put('Role', 'Agency'); insert p;
        return Database.query('SELECT Id FROM AccountPartner ORDER BY Id');
    }
    static void done() { System.assert(false, String.join(out, '\n')); }
    @IsTest static void both() {
        List<SObject> rows = pair('x'); count('before');
        results('partial', Database.delete(rows, false)); count('after'); done();
    }
    @IsTest static void bothStrict() {
        List<SObject> rows = pair('x');
        try { delete rows; out.add('delete=ok'); } catch (Exception e) { out.add('delete=' + e.getTypeName() + ' ' + mask(e.getMessage())); }
        count('after'); done();
    }
    @IsTest static void restore() {
        List<SObject> rows = pair('x'); delete rows[0]; count('deleted');
        try { results('undelete', Database.undelete(new List<Id>{rows[0].Id}, false)); } catch (Exception e) { out.add('undelete=' + e.getTypeName() + ' ' + mask(e.getMessage())); }
        count('after'); done();
    }
    @IsTest static void order() {
        Account a = new Account(Name = 'a'), b = new Account(Name = 'b'); insert new List<Account>{a, b};
        Contract c = new Contract(AccountId = a.Id); insert c;
        Order o = new Order(AccountId = a.Id, ContractId = c.Id, EffectiveDate = Date.today(), Status = 'Draft'); insert o;
        results('contract', Database.update(new List<SObject>{new Contract(Id = c.Id, AccountId = b.Id)}, false));
        out.add('same=' + ([SELECT AccountId FROM Order WHERE Id = :o.Id].AccountId == a.Id) + ',' + ([SELECT AccountId FROM Contract WHERE Id = :c.Id].AccountId == b.Id));
        results('description', Database.update(new List<SObject>{new Order(Id = o.Id, Description = 'x')}, false));
        results('sameContract', Database.update(new List<SObject>{new Order(Id = o.Id, ContractId = c.Id)}, false));
        results('sameAccount', Database.update(new List<SObject>{new Order(Id = o.Id, AccountId = a.Id)}, false));
        done();
    }
    @IsTest static void line() {
        for (Integer i = 0; i < 2; i++) {
            SObject w = i == 0 ? (SObject) new WorkOrderLineItem() : new WorkOrderLineItem(Subject = 'x');
            try { results('system' + i, Database.insert(new List<SObject>{w.clone(false, true)}, false, AccessLevel.SYSTEM_MODE)); } catch (Exception e) { out.add('system' + i + '=' + e.getTypeName() + ' ' + mask(e.getMessage())); }
            try { results('user' + i, Database.insert(new List<SObject>{w.clone(false, true)}, false, AccessLevel.USER_MODE)); } catch (Exception e) { out.add('user' + i + '=' + e.getTypeName() + ' ' + mask(e.getMessage())); }
        }
        done();
    }
}

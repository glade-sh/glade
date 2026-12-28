@IsTest private class BxContactTest {
    static void run(String op, Boolean all, String bad) {
        Account a = new Account(Name = 'a'), b = new Account(Name = 'b'); insert new List<Account>{ a, b };
        Contact s0 = new Contact(LastName = 's0', AccountId = a.Id), s1 = new Contact(LastName = 's1', AccountId = a.Id);
        insert new List<Contact>{ s0, s1 };
        List<Contact> l = new List<Contact>{ new Contact(LastName = 'n0', AccountId = a.Id), new Contact(Id = s0.Id, AccountId = b.Id),
            new Contact(LastName = 'n1'), new Contact(Id = s1.Id, Title = 't'), new Contact(LastName = 'n2', AccountId = b.Id) };
        if (op == 'insert') l = new List<Contact>{ new Contact(LastName = 'n0', AccountId = a.Id), new Contact(LastName = 'n1'), new Contact(LastName = 'n2', AccountId = b.Id) };
        if (op == 'update') l = new List<Contact>{ new Contact(Id = s0.Id, AccountId = b.Id), new Contact(Id = s1.Id, Title = 't') };
        System.Savepoint sp = Database.setSavepoint();
        Bx.clearBad(); if (bad != null) Bx.badB.add(bad);
        Bx.events.clear(); Bx.off = false; String r = '';
        try {
            List<String> texts = new List<String>();
            if (op == 'upsert') { for (Database.UpsertResult u : Database.upsert(l, all)) texts.add(u.isSuccess() ? (u.isCreated() ? 'new' : 'ok') : String.valueOf(u.getErrors()[0].getStatusCode())); }
            else { for (Database.SaveResult u : op == 'insert' ? Database.insert(l, all) : Database.update(l, all)) texts.add(u.isSuccess() ? 'ok' : String.valueOf(u.getErrors()[0].getStatusCode())); }
            r = ' = ' + String.join(texts, ' ');
        } catch (Exception e) { r = Bx.failure(e); }
        Bx.off = true; Bx.clearBad(); Database.rollback(sp);
        Bx.out.add(op + (all ? '' : ' part') + (bad == null ? '' : ' bad ' + bad) + ': ' + String.join(Bx.events, ' ') + r);
        delete [SELECT Id FROM Contact]; delete new List<Account>{ a, b };
    }
    @IsTest static void relations() {
        run('upsert', true, null); run('upsert', false, null); run('insert', false, null); run('update', false, null);
        run('upsert', false, 's0'); run('upsert', false, 'n0');
        Bx.done();
    }
}

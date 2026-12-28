@IsTest private class BxOneTest {
    static String text(List<Database.Error> e) { return String.valueOf(e[0].getStatusCode()) + ' ' + e[0].getMessage().left(60).replace('\n', ' '); }
    static void run(String op, Boolean insertIt, String how) {
        Bx_P__c stored = new Bx_P__c(Name = 'r', Ext__c = 'k'); if (!insertIt) insert stored;
        Bx_P__c row = insertIt ? new Bx_P__c(Name = 'r', Ext__c = 'k') : new Bx_P__c(Id = stored.Id, Name = 'r');
        if (op == 'upsert ext') row = new Bx_P__c(Name = 'r', Ext__c = 'k');
        System.Savepoint sp = Database.setSavepoint();
        Bx.clearBad();
        if (how == 'boomB') Bx.boomB.add('r'); if (how == 'boomA') Bx.boomA.add('r'); if (how == 'badB') Bx.badB.add('r'); if (how == 'badA') Bx.badA.add('r');
        Bx.events.clear(); Bx.off = false; String r;
        try {
            if (op == 'upsert') { Database.UpsertResult u = Database.upsert(row, false); r = u.isSuccess() ? 'ok' : text(u.getErrors()); }
            else if (op == 'upsert ext') { Database.UpsertResult u = Database.upsert(row, Bx_P__c.Ext__c, false); r = u.isSuccess() ? 'ok' : text(u.getErrors()); }
            else if (op == 'upsert list') { Database.UpsertResult u = Database.upsert(new List<Bx_P__c>{ row }, false)[0]; r = u.isSuccess() ? 'ok' : text(u.getErrors()); }
            else if (op == 'insert') { Database.SaveResult u = Database.insert(row, false); r = u.isSuccess() ? 'ok' : text(u.getErrors()); }
            else { Database.SaveResult u = Database.update(row, false); r = u.isSuccess() ? 'ok' : text(u.getErrors()); }
        } catch (Exception e) { r = Bx.failure(e); }
        Bx.off = true; Bx.clearBad();
        Bx.out.add(op + (insertIt ? ' new ' : ' stored ') + how + ': ' + String.join(Bx.events, ' ') + ' = ' + r + ' | ' + [SELECT COUNT() FROM Bx_P__c]);
        Database.rollback(sp);
        delete [SELECT Id FROM Bx_P__c];
        List<Bx_P__c> trash = [SELECT Id FROM Bx_P__c WHERE IsDeleted = true ALL ROWS];
        if (!trash.isEmpty()) Database.emptyRecycleBin(trash);
    }
    @IsTest static void created() {
        for (String how : new List<String>{ 'boomB', 'boomA', 'badB' }) { run('upsert', true, how); run('upsert ext', true, how); run('upsert list', true, how); run('insert', true, how); }
        Bx.done();
    }
    @IsTest static void stored() {
        for (String how : new List<String>{ 'boomB', 'boomA', 'badA' }) { run('upsert', false, how); run('upsert ext', false, how); run('upsert list', false, how); run('update', false, how); }
        Bx.done();
    }
}

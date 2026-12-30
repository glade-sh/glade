@IsTest private class RqUpsert {
    // fresh new rows and known rows under `parents` parents. A flow writes one of `values` texts to the parent of each row.
    static void go(Integer known, Integer fresh, Integer parents, Integer values, Boolean byKey, Boolean whole) {
        List<RqP__c> ups = new List<RqP__c>(); for (Integer i = 0; i < parents; i++) ups.add(new RqP__c(Name = 'p' + i)); insert ups;
        List<RqC__c> old = new List<RqC__c>(); for (Integer i = 0; i < known; i++) old.add(new RqC__c(Name = 'o', Up__c = ups[Math.mod(i, parents)].Id, Amount__c = 1, Ext__c = 'k' + i)); insert old;
        List<RqC__c> rows = new List<RqC__c>();
        for (Integer i = 0; i < Math.max(known, fresh); i++) {
            String name = 'n' + Math.mod(i, values);
            if (i < fresh) rows.add(new RqC__c(Name = name, Up__c = ups[Math.mod(i, parents)].Id, Amount__c = 1, Mode__c = 'note', Ext__c = 'f' + i));
            if (i < known) rows.add(byKey ? new RqC__c(Name = name, Mode__c = 'note', Ext__c = 'k' + i) : new RqC__c(Id = old[i].Id, Name = name, Mode__c = 'note'));
        }
        RqLog.active = true; Integer s = Limits.getDmlStatements(), w = Limits.getDmlRows(), q = Limits.getQueries(); Integer good = 0; List<String> bad = new List<String>(); Set<String> texts = new Set<String>();
        try {
            List<Database.UpsertResult> l = byKey ? Database.upsert(rows, RqC__c.Ext__c, whole) : Database.upsert(rows, whole);
            for (Integer i = 0; i < l.size(); i++) if (l[i].isSuccess()) good++; else { bad.add('' + i); texts.add(l[i].getErrors()[0].getStatusCode() + ' ' + l[i].getErrors()[0].getMessage().right(190)); }
        } catch (DmlException e) { for (Integer i = 0; i < e.getNumDml(); i++) { bad.add('caught ' + e.getDmlIndex(i)); texts.add(e.getDmlType(i) + ' ' + e.getDmlMessage(i).right(190)); } }
        String used = 'statements ' + (Limits.getDmlStatements() - s) + ' rows ' + (Limits.getDmlRows() - w) + ' queries ' + (Limits.getQueries() - q);
        List<String> kept = new List<String>(); for (RqP__c p : [SELECT Name, Total__c, Note__c FROM RqP__c ORDER BY Name LIMIT 4]) kept.add(p.Name + ':' + p.Total__c + '/' + p.Note__c);
        System.assert(false, 'OBS ok ' + good + ' bad [' + String.join(bad, ' ').left(300) + '] | ' + used + ' | ' + String.join(kept, ' ') + ' | ' + String.valueOf(texts).left(700) + ' | ' + String.join(RqLog.log, ' ').left(2200));
    }
    @IsTest static void new13_id_atomic() { go(0, 13, 1, 13, false, true); }
    @IsTest static void new13_id_partial() { go(0, 13, 1, 13, false, false); }
    @IsTest static void new13_key_atomic() { go(0, 13, 1, 13, true, true); }
    @IsTest static void new13_key_partial() { go(0, 13, 1, 13, true, false); }
    @IsTest static void old13_id_atomic() { go(13, 0, 1, 13, false, true); }
    @IsTest static void old13_id_partial() { go(13, 0, 1, 13, false, false); }
    @IsTest static void old13_key_atomic() { go(13, 0, 1, 13, true, true); }
    @IsTest static void old13_key_partial() { go(13, 0, 1, 13, true, false); }
    @IsTest static void both12_id_atomic() { go(12, 12, 1, 12, false, true); }
    @IsTest static void both12_id_partial() { go(12, 12, 1, 12, false, false); }
    @IsTest static void both12_key_atomic() { go(12, 12, 1, 12, true, true); }
    @IsTest static void both12_key_partial() { go(12, 12, 1, 12, true, false); }
    @IsTest static void both13_id_atomic() { go(13, 13, 1, 13, false, true); }
    @IsTest static void both13_id_partial() { go(13, 13, 1, 13, false, false); }
    @IsTest static void both13_key_atomic() { go(13, 13, 1, 13, true, true); }
    @IsTest static void both13_key_partial() { go(13, 13, 1, 13, true, false); }
    @IsTest static void both7_id_atomic() { go(7, 7, 1, 7, false, true); }
    @IsTest static void both7_id_partial() { go(7, 7, 1, 7, false, false); }
    @IsTest static void both7_key_atomic() { go(7, 7, 1, 7, true, true); }
    @IsTest static void both7_key_partial() { go(7, 7, 1, 7, true, false); }
    @IsTest static void three_id_atomic() { go(100, 100, 1, 3, false, true); }
    @IsTest static void three_id_partial() { go(100, 100, 1, 3, false, false); }
    @IsTest static void three_key_atomic() { go(100, 100, 1, 3, true, true); }
    @IsTest static void three_key_partial() { go(100, 100, 1, 3, true, false); }
    @IsTest static void fifty_id_atomic() { go(50, 50, 1, 50, false, true); }
    @IsTest static void fifty_id_partial() { go(50, 50, 1, 50, false, false); }
    @IsTest static void fifty_key_atomic() { go(50, 50, 1, 50, true, true); }
    @IsTest static void fifty_key_partial() { go(50, 50, 1, 50, true, false); }
    @IsTest static void control() { RqP__c p = new RqP__c(Name = 'p'); insert p; insert new RqC__c(Name = 'a', Up__c = p.Id, Amount__c = 1); System.assertEquals(1, [SELECT Total__c FROM RqP__c].Total__c); }
}

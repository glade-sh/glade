@IsTest private class RqTest {
    static List<RqP__c> ups;
    static RqC__c row(Integer up, String name, String mode, String hintText) { return new RqC__c(Name = name, Up__c = ups[up].Id, Amount__c = 1, Mode__c = mode, Hint__c = hintText); }
    // plain rows first for an update, so that the same change is asked of both
    static void go(String op, Boolean whole, List<RqC__c> rows) {
        if (op == 'update') {
            List<String> modes = new List<String>(), hints = new List<String>();
            for (RqC__c r : rows) { modes.add(r.Mode__c); hints.add(r.Hint__c); r.Mode__c = null; r.Hint__c = null; }
            insert rows;
            List<RqC__c> next = new List<RqC__c>();
            for (Integer i = 0; i < rows.size(); i++) next.add(new RqC__c(Id = rows[i].Id, Mode__c = modes[i], Hint__c = hints[i], Amount__c = 2));
            rows = next;
        }
        RqLog.active = true; List<String> out = new List<String>();
        Integer s = Limits.getDmlStatements(), n = Limits.getDmlRows(), q = Limits.getQueries();
        try {
            List<Database.SaveResult> l = op == 'insert' ? Database.insert(rows, whole) : Database.update(rows, whole);
            Integer good = 0;
            for (Integer i = 0; i < l.size(); i++) if (l[i].isSuccess()) good++; else if (l.size() < 9) out.add(i + ' ' + l[i].getErrors()[0].getStatusCode() + ' ' + l[i].getErrors()[0].getMessage());
            out.add('ok ' + good);
        } catch (DmlException e) { for (Integer i = 0; i < e.getNumDml(); i++) out.add('caught ' + e.getDmlIndex(i) + ' ' + e.getDmlType(i) + ' ' + e.getDmlMessage(i)); }
        String used = 'statements ' + (Limits.getDmlStatements() - s) + ' rows ' + (Limits.getDmlRows() - n) + ' queries ' + (Limits.getQueries() - q);
        List<String> kept = new List<String>(); for (RqP__c p : [SELECT Name, Total__c, Note__c FROM RqP__c ORDER BY Name]) kept.add(p.Name + ':' + p.Total__c + '/' + p.Note__c);
        System.assert(false, 'OBS ' + String.join(RqLog.log, ' ').left(3000) + ' | ' + String.join(out, ' ; ') + ' | ' + used + ' | ' + String.join(kept, ' '));
    }
    static void begin() { ups = new List<RqP__c>{ new RqP__c(Name = 'p'), new RqP__c(Name = 'q') }; insert ups; }
    @IsTest static void early_insert_atomic() { begin(); go('insert', true, new List<RqC__c>{ row(0, 'a', 'mark', null), row(0, 'b', 'mark', 'early'), row(1, 'c', 'mark', null) }); }
    @IsTest static void early_insert_partial() { begin(); go('insert', false, new List<RqC__c>{ row(0, 'a', 'mark', null), row(0, 'b', 'mark', 'early'), row(1, 'c', 'mark', null) }); }
    @IsTest static void early_update_atomic() { begin(); go('update', true, new List<RqC__c>{ row(0, 'a', 'mark', null), row(0, 'b', 'mark', 'early'), row(1, 'c', 'mark', null) }); }
    @IsTest static void early_update_partial() { begin(); go('update', false, new List<RqC__c>{ row(0, 'a', 'mark', null), row(0, 'b', 'mark', 'early'), row(1, 'c', 'mark', null) }); }
    @IsTest static void late_insert_atomic() { begin(); go('insert', true, new List<RqC__c>{ row(0, 'a', 'mark', null), row(0, 'b', 'mark', 'late'), row(1, 'c', 'mark', null) }); }
    @IsTest static void late_insert_partial() { begin(); go('insert', false, new List<RqC__c>{ row(0, 'a', 'mark', null), row(0, 'b', 'mark', 'late'), row(1, 'c', 'mark', null) }); }
    @IsTest static void late_update_atomic() { begin(); go('update', true, new List<RqC__c>{ row(0, 'a', 'mark', null), row(0, 'b', 'mark', 'late'), row(1, 'c', 'mark', null) }); }
    @IsTest static void late_update_partial() { begin(); go('update', false, new List<RqC__c>{ row(0, 'a', 'mark', null), row(0, 'b', 'mark', 'late'), row(1, 'c', 'mark', null) }); }
    @IsTest static void earlyRaise_insert_atomic() { begin(); go('insert', true, new List<RqC__c>{ row(0, 'a', 'raise', null), row(0, 'b', 'raise', 'early'), row(1, 'c', 'raise', null) }); }
    @IsTest static void earlyRaise_insert_partial() { begin(); go('insert', false, new List<RqC__c>{ row(0, 'a', 'raise', null), row(0, 'b', 'raise', 'early'), row(1, 'c', 'raise', null) }); }
    @IsTest static void earlyRaise_update_atomic() { begin(); go('update', true, new List<RqC__c>{ row(0, 'a', 'raise', null), row(0, 'b', 'raise', 'early'), row(1, 'c', 'raise', null) }); }
    @IsTest static void earlyRaise_update_partial() { begin(); go('update', false, new List<RqC__c>{ row(0, 'a', 'raise', null), row(0, 'b', 'raise', 'early'), row(1, 'c', 'raise', null) }); }
    @IsTest static void lateStop_insert_atomic() { begin(); go('insert', true, new List<RqC__c>{ row(0, 'a', 'mark', 'late'), row(1, 'b', 'mark', 'stop') }); }
    @IsTest static void lateStop_insert_partial() { begin(); go('insert', false, new List<RqC__c>{ row(0, 'a', 'mark', 'late'), row(1, 'b', 'mark', 'stop') }); }
    @IsTest static void lateStop_update_atomic() { begin(); go('update', true, new List<RqC__c>{ row(0, 'a', 'mark', 'late'), row(1, 'b', 'mark', 'stop') }); }
    @IsTest static void lateStop_update_partial() { begin(); go('update', false, new List<RqC__c>{ row(0, 'a', 'mark', 'late'), row(1, 'b', 'mark', 'stop') }); }
    @IsTest static void lateStopGood_insert_atomic() { begin(); go('insert', true, new List<RqC__c>{ row(0, 'a', 'mark', 'late'), row(1, 'b', 'mark', 'stop'), row(1, 'c', 'mark', null) }); }
    @IsTest static void lateStopGood_insert_partial() { begin(); go('insert', false, new List<RqC__c>{ row(0, 'a', 'mark', 'late'), row(1, 'b', 'mark', 'stop'), row(1, 'c', 'mark', null) }); }
    @IsTest static void lateStopGood_update_atomic() { begin(); go('update', true, new List<RqC__c>{ row(0, 'a', 'mark', 'late'), row(1, 'b', 'mark', 'stop'), row(1, 'c', 'mark', null) }); }
    @IsTest static void lateStopGood_update_partial() { begin(); go('update', false, new List<RqC__c>{ row(0, 'a', 'mark', 'late'), row(1, 'b', 'mark', 'stop'), row(1, 'c', 'mark', null) }); }
    @IsTest static void stop_insert_atomic() { begin(); go('insert', true, new List<RqC__c>{ row(0, 'a', 'mark', 'stop'), row(1, 'b', 'mark', 'stop') }); }
    @IsTest static void stop_insert_partial() { begin(); go('insert', false, new List<RqC__c>{ row(0, 'a', 'mark', 'stop'), row(1, 'b', 'mark', 'stop') }); }
    @IsTest static void stop_update_atomic() { begin(); go('update', true, new List<RqC__c>{ row(0, 'a', 'mark', 'stop'), row(1, 'b', 'mark', 'stop') }); }
    @IsTest static void stop_update_partial() { begin(); go('update', false, new List<RqC__c>{ row(0, 'a', 'mark', 'stop'), row(1, 'b', 'mark', 'stop') }); }
    @IsTest static void note_insert_atomic() { begin(); go('insert', true, new List<RqC__c>{ row(0, 'a', 'note', null), row(1, 'b', 'note', null), row(0, 'c', 'note', null), row(1, 'd', 'note', null), row(0, 'e', 'note', null) }); }
    @IsTest static void note_insert_partial() { begin(); go('insert', false, new List<RqC__c>{ row(0, 'a', 'note', null), row(1, 'b', 'note', null), row(0, 'c', 'note', null), row(1, 'd', 'note', null), row(0, 'e', 'note', null) }); }
    @IsTest static void note_update_atomic() { begin(); go('update', true, new List<RqC__c>{ row(0, 'a', 'note', null), row(1, 'b', 'note', null), row(0, 'c', 'note', null), row(1, 'd', 'note', null), row(0, 'e', 'note', null) }); }
    @IsTest static void note_update_partial() { begin(); go('update', false, new List<RqC__c>{ row(0, 'a', 'note', null), row(1, 'b', 'note', null), row(0, 'c', 'note', null), row(1, 'd', 'note', null), row(0, 'e', 'note', null) }); }
    @IsTest static void noteSame_insert_atomic() { begin(); go('insert', true, new List<RqC__c>{ row(0, 'a', 'note', null), row(1, 'a', 'note', null), row(0, 'a', 'note', null), row(1, 'a', 'note', null) }); }
    @IsTest static void noteSame_insert_partial() { begin(); go('insert', false, new List<RqC__c>{ row(0, 'a', 'note', null), row(1, 'a', 'note', null), row(0, 'a', 'note', null), row(1, 'a', 'note', null) }); }
    @IsTest static void noteSame_update_atomic() { begin(); go('update', true, new List<RqC__c>{ row(0, 'a', 'note', null), row(1, 'a', 'note', null), row(0, 'a', 'note', null), row(1, 'a', 'note', null) }); }
    @IsTest static void noteSame_update_partial() { begin(); go('update', false, new List<RqC__c>{ row(0, 'a', 'note', null), row(1, 'a', 'note', null), row(0, 'a', 'note', null), row(1, 'a', 'note', null) }); }
    // 200 rows with 200 names under two masters: is there a statement for each name?
    @IsTest static void noteMany_insert() { begin(); List<RqC__c> l = new List<RqC__c>(); for (Integer i = 0; i < 200; i++) l.add(row(Math.mod(i, 2), 'n' + (1000 + i), 'note', null)); go('insert', true, l); }
    @IsTest static void noteMany_update() { begin(); List<RqC__c> l = new List<RqC__c>(); for (Integer i = 0; i < 200; i++) l.add(row(Math.mod(i, 2), 'n' + (1000 + i), 'note', null)); go('update', true, l); }
    @IsTest static void control() { begin(); insert row(0, 'a', null, null); System.assertEquals(1, [SELECT Total__c FROM RqP__c WHERE Name = 'p'].Total__c); }
}

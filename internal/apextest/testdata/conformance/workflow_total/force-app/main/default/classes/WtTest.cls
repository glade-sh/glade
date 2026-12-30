@IsTest
private class WtTest {
    static List<String> out = new List<String>();
    static SObject make(String type, Map<String, Object> f) { SObject r = (SObject) System.Type.forName(type).newInstance(); for (String k : f.keySet()) r.put(k, f.get(k)); return r; }
    static SObject parent(String kind, String name) { SObject p = make('Wt' + kind + 'P__c', new Map<String, Object>{ 'Name' => name }); insert p; return p; }
    static SObject row(String kind, SObject p, String name, Integer amount) { return make('Wt' + kind + 'C__c', new Map<String, Object>{ 'Name' => name, 'Up__c' => p.Id, 'Amount__c' => amount }); }
    static List<SObject> rows(String kind) { return (List<SObject>) Type.forName('List<Wt' + kind + 'C__c>').newInstance(); }
    static void go(String title, String op, List<SObject> l, String how) {
        String got = ''; WtLog.log.clear(); WtLog.active = true;
        try {
            if (how == 'statement') { if (op == 'insert') insert l; else if (op == 'update') update l; else upsert l; got = 'done'; }
            else if (op == 'upsert') { for (Database.UpsertResult r : Database.upsert(l, false)) got += r.isSuccess() ? '+' : '[' + r.getErrors()[0].getStatusCode().name() + ' ' + r.getErrors()[0].getMessage() + ']'; }
            else { List<Database.SaveResult> s = op == 'insert' ? Database.insert(l, false) : Database.update(l, false); for (Database.SaveResult r : s) got += r.isSuccess() ? '+' : '[' + r.getErrors()[0].getStatusCode().name() + ' ' + r.getErrors()[0].getMessage() + ']'; }
        } catch (DmlException e) { got = 'caught ' + e.getDmlIndex(0) + ' ' + e.getDmlType(0).name() + ' ' + e.getDmlMessage(0); }
        WtLog.active = false;
        List<String> kept = new List<String>();
        String kind = l[0].getSObjectType().getDescribe().getName().substring(2, 3);
        for (SObject p : Database.query('SELECT Name, Total__c, Most__c FROM Wt' + kind + 'P__c ORDER BY Name')) kept.add(p.get('Name') + '=' + p.get('Total__c') + '/' + p.get('Most__c'));
        out.add(title + ' ' + how + ': ' + String.join(WtLog.log, ' ') + ' result=' + got + ' stored ' + String.join(kept, ' '));
    }
    static void inserts(String k, String name) {
        for (String how : new List<String>{ 'statement', 'partial' }) {
            Savepoint sp = Database.setSavepoint();
            List<SObject> l = rows(k); l.add(row(k, parent(k, name), 'up', 1)); if (how == 'partial') l.add(row(k, parent(k, 'free'), 'up', 2)); go(name + ' insert', 'insert', l, how);
            Database.rollback(sp);
        }
        System.assert(false, 'OBS ' + String.join(out, '\n'));
    }
    static void changes(String k) {
        SObject p = parent(k, 'p'); List<SObject> l = rows(k); l.add(row(k, p, 'a', 1)); l.add(row(k, p, 'b', 2)); insert l;
        List<SObject> one = rows(k); one.add(make('Wt' + k + 'C__c', new Map<String, Object>{ 'Id' => l[0].Id, 'Name' => 'up' })); go('rename', 'update', one, 'statement');
        List<SObject> two = rows(k); two.add(make('Wt' + k + 'C__c', new Map<String, Object>{ 'Id' => l[1].Id, 'Name' => 'up', 'Amount__c' => 4 })); go('amount', 'upsert', two, 'partial');
        List<SObject> three = rows(k); three.add(row(k, p, 'back', 9)); go('new back', 'insert', three, 'statement');
        List<SObject> four = rows(k); four.add(make('Wt' + k + 'C__c', new Map<String, Object>{ 'Id' => three[0].Id, 'Amount__c' => 9 })); go('put back', 'update', four, 'statement');
        System.assert(false, 'OBS ' + String.join(out, '\n'));
    }
    static void over(String k) {
        List<SObject> l = rows(k); l.add(row(k, parent(k, 'guard'), 'back', 50)); go('over then back', 'insert', l, 'statement');
        System.assert(false, 'OBS ' + String.join(out, '\n'));
    }
    @IsTest static void control() { SObject p = parent('M', 'p'); insert row('M', p, 'plain', 3); System.assertEquals(3, [SELECT Total__c FROM WtMP__c].Total__c); }
    @IsTest static void Mplain() { inserts('M', 'p'); }
    @IsTest static void Mguard() { inserts('M', 'guard'); }
    @IsTest static void Mruled() { inserts('M', 'ruled'); }
    @IsTest static void Mchange() { changes('M'); }
    @IsTest static void Fplain() { inserts('F', 'p'); }
    @IsTest static void Fguard() { inserts('F', 'guard'); }
    @IsTest static void Fruled() { inserts('F', 'ruled'); }
    @IsTest static void Fchange() { changes('F'); }
    @IsTest static void Dplain() { inserts('D', 'p'); }
    @IsTest static void Dguard() { inserts('D', 'guard'); }
    @IsTest static void Druled() { inserts('D', 'ruled'); }
    @IsTest static void Dchange() { changes('D'); }
    @IsTest static void Bplain() { inserts('B', 'p'); }
    @IsTest static void Bguard() { inserts('B', 'guard'); }
    @IsTest static void Bruled() { inserts('B', 'ruled'); }
    @IsTest static void Bchange() { changes('B'); }
    @IsTest static void Vplain() { inserts('V', 'p'); }
    @IsTest static void Vguard() { inserts('V', 'guard'); }
    @IsTest static void Vruled() { inserts('V', 'ruled'); }
    @IsTest static void Vchange() { changes('V'); }
    @IsTest static void Kplain() { inserts('K', 'p'); }
    @IsTest static void Kguard() { inserts('K', 'guard'); }
    @IsTest static void Kruled() { inserts('K', 'ruled'); }
    @IsTest static void Kchange() { changes('K'); }
    @IsTest static void Mover() { over('M'); }
    @IsTest static void Bover() { over('B'); }
}

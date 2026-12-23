@IsTest
private class L2Br {
    static List<String> out = new List<String>();
    static Map<String, Schema.SObjectType> g = Schema.getGlobalDescribe();
    static SObject make(String type, Map<String, Object> v) {
        SObject r = g.get(type).newSObject(null, true); Map<String, Schema.SObjectField> m = g.get(type).getDescribe().fields.getMap();
        for (String k : v.keySet()) if (m.containsKey(k)) r.put(k, v.get(k));
        return r;
    }
    static SObject cfg() { return make('ApptBundleConfig', new Map<String, Object>{'Name' => 'cfg'}); }
    static SObject pol(Integer p) { return make('ApptBundlePolicy', new Map<String, Object>{'Name' => 'pol' + p, 'Priority' => p}); }
    static void err(List<String> s, Integer i, Boolean ok, List<Database.Error> errors) {
        if (ok) { s.add(i + ':ok'); return; }
        for (Database.Error e : errors) s.add(i + ':' + e.getStatusCode() + ':' + e.getFields() + ':' + e.getMessage());
    }
    static void show(String n, List<String> s) { out.add(n + '=' + String.join(s, ' | ').replaceAll('\\b(?=\\w*\\d)[a-zA-Z0-9]{15}([A-Z0-5]{3})?\\b', '<id>')); }
    static void ins(String n, List<SObject> rows, Boolean all) {
        List<String> s = new List<String>();
        try { Integer i = 0; for (Database.SaveResult r : Database.insert(rows, all)) err(s, i++, r.isSuccess(), r.getErrors()); } catch (Exception e) { s.add(e.getTypeName() + ' ' + e.getMessage()); }
        show(n, s);
    }
    static void upd(String n, List<SObject> rows, Boolean all) {
        List<String> s = new List<String>();
        try { Integer i = 0; for (Database.SaveResult r : Database.update(rows, all)) err(s, i++, r.isSuccess(), r.getErrors()); } catch (Exception e) { s.add(e.getTypeName() + ' ' + e.getMessage()); }
        show(n, s);
    }
    static void ups(String n, SObject r, Boolean all) {
        List<String> s = new List<String>();
        try { Database.UpsertResult u = Database.upsert(r, all); err(s, 0, u.isSuccess(), u.getErrors()); } catch (Exception e) { s.add(e.getTypeName() + ' ' + e.getMessage()); }
        show(n, s);
    }
    static void und(String n, List<SObject> rows) {
        List<String> s = new List<String>();
        try { Integer i = 0; for (Database.UndeleteResult r : Database.undelete(rows, false)) err(s, i++, r.isSuccess(), r.getErrors()); } catch (Exception e) { s.add(e.getTypeName() + ' ' + e.getMessage()); }
        show(n, s);
    }
    static void count(String n, String type) { out.add(n + '=' + Database.countQuery('SELECT COUNT() FROM ' + type)); }
    static void need(String type) { if (g.get(type) == null) { out.add('absent'); done(); } }
    static void done() { System.assert(false, String.join(out, '\n')); }
    static void upsAll(String n, List<ApptBundlePolicy> rows) {
        List<String> s = new List<String>();
        try { Integer i = 0; for (Database.UpsertResult r : Database.upsert(rows, false)) err(s, i++, r.isSuccess(), r.getErrors()); } catch (Exception e) { s.add(e.getTypeName() + ' ' + e.getMessage()); }
        show(n, s);
    }
    static void rows(String n) { List<String> s = new List<String>(); for (SObject r : Database.query('SELECT Name, Priority FROM ApptBundlePolicy ORDER BY Name, Priority')) s.add(r.get('Name') + ':' + r.get('Priority')); show(n, s); }
    @IsTest static void partial() {
        System.Savepoint sp = Database.setSavepoint();
        List<SObject> p = new List<SObject>{pol(1), pol(2)}; insert p;
        p[0].put('Priority', 2); p[1].put('Priority', 1); p[1].put('LimitAmountOfBundleMembers', 1);
        upd('swapSecondFails', p, false); rows('swapSecondFailsRows'); Database.rollback(sp);
        p = new List<SObject>{pol(1), pol(2)}; insert p;
        p[0].put('Priority', 2); p[0].put('LimitAmountOfBundleMembers', 1); p[1].put('Priority', 1);
        upd('swapFirstFails', p, false); rows('swapFirstFailsRows'); Database.rollback(sp);
        upsAll('upsertPair', new List<ApptBundlePolicy>{(ApptBundlePolicy) pol(1), (ApptBundlePolicy) pol(1)}); rows('upsertPairRows'); Database.rollback(sp);
        upsAll('upsertPairFree', new List<ApptBundlePolicy>{(ApptBundlePolicy) pol(1), (ApptBundlePolicy) pol(1), (ApptBundlePolicy) pol(3)}); rows('upsertPairFreeRows'); Database.rollback(sp);
        done();
    }
    @IsTest static void restore() {
        System.Savepoint sp = Database.setSavepoint();
        List<SObject> c = new List<SObject>{cfg(), cfg()}; insert c; delete c; und('configs', c); count('configRows', 'ApptBundleConfig'); Database.rollback(sp);
        SObject a = pol(1); insert a; delete a; SObject b = pol(1); insert b; delete b;
        und('policies', new List<SObject>{a, b}); rows('policiesRows'); Database.rollback(sp);
        done();
    }
    @IsTest static void customUnique() {
        System.Savepoint sp = Database.setSavepoint();
        SObject a = pol(1); a.put('Ext__c', 'x'); insert a; SObject b = pol(2); b.put('Ext__c', 'x');
        ins('extUsed', new List<SObject>{b}, false);
        b = pol(1); b.put('Ext__c', 'x'); ins('extAndPriorityUsed', new List<SObject>{b}, false);
        b = pol(2); insert b; b.put('Ext__c', 'X'); upd('extUpdate', new List<SObject>{b}, false);
        a.put('Ext__c', 'y'); b.put('Ext__c', 'x'); upd('extSwap', new List<SObject>{b, a}, false); Database.rollback(sp);
        List<SObject> two = new List<SObject>{pol(1), pol(2)}; two[0].put('Ext__c', 'x'); two[1].put('Ext__c', 'x'); ins('extPair', two, false); rows('extPairRows');
        done();
    }
}

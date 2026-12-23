@IsTest
private class L2Bs {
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
    static String q(Exception e) { String s = e.getTypeName() + ' ' + e.getMessage(); return s; }
    static void one(String n, SObject r, Boolean upd) {
        List<String> s = new List<String>();
        try { if (upd) update r; else insert r; s.add('ok'); } catch (Exception e) { s.add(q(e)); }
        show(n, s);
    }
    static SObject ext(Integer p, String x) { SObject r = pol(p); r.put('Ext__c', x); return r; }
    @IsTest static void allRows() {
        System.Savepoint sp = Database.setSavepoint();
        List<SObject> p = new List<SObject>{pol(1), pol(2)}; insert p;
        p[0].put('Priority', 2); p[1].put('Priority', 1); p[1].put('LimitAmountOfBundleMembers', 1);
        upd('swapSecondFails', p, true); rows('swapSecondFailsRows'); Database.rollback(sp);
        p = new List<SObject>{pol(1), pol(2)}; insert p;
        p[0].put('Priority', 2); p[0].put('LimitAmountOfBundleMembers', 1); p[1].put('Priority', 1);
        upd('swapFirstFails', p, true); Database.rollback(sp);
        p = new List<SObject>{pol(1), pol(2), pol(3)}; insert p;
        p[0].put('Priority', 2); p[1].put('Priority', 3); p[2].put('Priority', 4); p[2].put('LimitAmountOfBundleMembers', 1);
        upd('chain', p, false); rows('chainRows'); Database.rollback(sp);
        p = new List<SObject>{pol(1), pol(2), pol(3)}; insert p;
        p[0].put('Priority', 4); p[1].put('Priority', 4);
        upd('updatePair', p, false); rows('updatePairRows'); Database.rollback(sp);
        p = new List<SObject>{pol(1), pol(2)}; insert p; p[0].put('Priority', 4); p[1].put('Priority', 4);
        upd('updatePairAll', p, true); Database.rollback(sp);
        ins('insertPairAll', new List<SObject>{pol(1), pol(1)}, true); Database.rollback(sp);
        List<SObject> c = new List<SObject>{cfg(), cfg()}; insert c; delete c; und('oneConfig', new List<SObject>{c[0]}); count('oneConfigRows', 'ApptBundleConfig');
        done();
    }
    @IsTest static void customAll() {
        System.Savepoint sp = Database.setSavepoint();
        insert ext(1, 'x');
        one('extUsed', ext(2, 'x'), false);
        one('extAndPriorityUsed', ext(1, 'x'), false);
        one('priorityUsed', ext(1, 'z'), false);
        SObject b = pol(2); insert b; b.put('Ext__c', 'X'); one('extUpdate', b, true); b.put('Priority', 1); one('extPriorityUpdate', b, true);
        Database.rollback(sp);
        ins('extPairAll', new List<SObject>{ext(1, 'x'), ext(2, 'x')}, true); Database.rollback(sp);
        SObject a = ext(1, 'x'); b = ext(2, 'y'); insert new List<SObject>{a, b}; a.put('Ext__c', 'y'); b.put('Ext__c', 'x');
        upd('extSwapAll', new List<SObject>{a, b}, true); Database.rollback(sp);
        a = ext(1, 'x'); insert a; delete a; insert ext(2, 'x'); und('extUndelete', new List<SObject>{a}); Database.rollback(sp);
        a = ext(1, 'x'); b = ext(2, 'y'); insert new List<SObject>{a, b}; a.put('Ext__c', 'y'); b.put('Ext__c', 'x'); b.put('LimitAmountOfBundleMembers', 1);
        upd('extSwapSecondFails', new List<SObject>{a, b}, false); Database.rollback(sp);
        upsAll('extUpsertPair', new List<ApptBundlePolicy>{(ApptBundlePolicy) ext(1, 'x'), (ApptBundlePolicy) ext(2, 'x')});
        done();
    }
}

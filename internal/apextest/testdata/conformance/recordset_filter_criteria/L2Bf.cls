@IsTest
private class L2Bf {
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
    @IsTest static void flow() {
        System.Savepoint sp = Database.setSavepoint();
        insert pol(1);
        ins('flowInsert', new List<SObject>{pol(700)}, false); rows('flowInsertRows'); Database.rollback(sp);
        insert pol(1); SObject b = pol(2); insert b; b.put('Priority', 700); upd('flowUpdate', new List<SObject>{b}, false); rows('flowUpdateRows'); Database.rollback(sp);
        ins('flowFree', new List<SObject>{pol(700)}, false); rows('flowFreeRows');
        done();
    }
}

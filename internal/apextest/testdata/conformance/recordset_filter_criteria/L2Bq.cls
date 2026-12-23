@IsTest
private class L2Bq {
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
    @IsTest static void config() {
        need('ApptBundleConfig');
        System.Savepoint sp = Database.setSavepoint();
        ins('pairPartial', new List<SObject>{cfg(), cfg()}, false); count('pairPartialRows', 'ApptBundleConfig'); Database.rollback(sp);
        ins('first', new List<SObject>{cfg()}, false); ups('upsertSecond', cfg(), false); ins('insertSecond', new List<SObject>{cfg()}, false); ins('insertTwoMore', new List<SObject>{cfg(), cfg()}, false); count('secondRows', 'ApptBundleConfig'); Database.rollback(sp);
        SObject a = cfg(); insert a; upd('updateOnly', new List<SObject>{a}, false); delete a; ins('afterDelete', new List<SObject>{cfg()}, false); und('undeleteSecond', new List<SObject>{a}); count('undeleteRows', 'ApptBundleConfig'); Database.rollback(sp);
        done();
    }
    @IsTest static void policy() {
        need('ApptBundlePolicy');
        System.Savepoint sp = Database.setSavepoint();
        ins('pairSamePartial', new List<SObject>{pol(1), pol(1), pol(2)}, false); count('pairSameRows', 'ApptBundlePolicy'); Database.rollback(sp);
        List<SObject> p = new List<SObject>{pol(1), pol(2)}; insert p;
        upd('updateSame', p, false);
        p[0].put('Priority', 2); upd('updateToUsed', new List<SObject>{p[0]}, false);
        p[1].put('Priority', 1); upd('swap', p, false);
        p[0].put('Priority', 5); p[1].put('Priority', 5); upd('bothToFive', p, false);
        p[0].put('Priority', 3); p[1].put('Priority', 1); upd('chain', p, false);
        ups('upsertUsed', pol(3), false); ups('upsertFree', pol(9), false);
        Database.rollback(sp);
        SObject a = pol(1); insert a; delete a; ins('afterDelete', new List<SObject>{pol(1)}, false); und('undeleteUsed', new List<SObject>{a}); Database.rollback(sp);
        done();
    }
}

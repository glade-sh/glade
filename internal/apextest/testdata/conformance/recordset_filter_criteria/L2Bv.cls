@IsTest
private class L2Bv {
    static List<String> out = new List<String>();
    static ApptBundlePolicy pol(Integer p) { return new ApptBundlePolicy(Name = 'pol' + p, Priority = p); }
    static void err(List<String> s, Integer i, Boolean ok, List<Database.Error> errors) {
        if (ok) { s.add(i + ':ok'); return; }
        for (Database.Error e : errors) s.add(i + ':' + e.getStatusCode() + ':' + e.getFields() + ':' + e.getMessage());
    }
    static void show(String n, List<String> s) { out.add(n + '=' + String.join(s, ' | ').replaceAll('\\b(?=\\w*\\d)[a-zA-Z0-9]{15}([A-Z0-5]{3})?\\b', '<id>')); }
    static void upd(String n, List<ApptBundlePolicy> rows, Boolean all) {
        List<String> s = new List<String>();
        try { Integer i = 0; for (Database.SaveResult r : Database.update(rows, all)) err(s, i++, r.isSuccess(), r.getErrors()); } catch (Exception e) { s.add(e.getTypeName() + ' ' + e.getMessage()); }
        show(n, s); state(n + 'Rows');
    }
    static void ups(String n, List<ApptBundlePolicy> rows, Boolean all) {
        List<String> s = new List<String>();
        try { Integer i = 0; for (Database.UpsertResult r : Database.upsert(rows, all)) err(s, i++, r.isSuccess(), r.getErrors()); } catch (Exception e) { s.add(e.getTypeName() + ' ' + e.getMessage()); }
        show(n, s); state(n + 'Rows');
    }
    static void und(String n, List<ApptBundlePolicy> rows) {
        List<String> s = new List<String>();
        try { Integer i = 0; for (Database.UndeleteResult r : Database.undelete(rows, false)) err(s, i++, r.isSuccess(), r.getErrors()); } catch (Exception e) { s.add(e.getTypeName() + ' ' + e.getMessage()); }
        show(n, s); state(n + 'Rows');
    }
    static void state(String n) { List<String> s = new List<String>(); for (ApptBundlePolicy r : [SELECT Name, Priority FROM ApptBundlePolicy ORDER BY Name, Priority]) s.add('[' + r.Name + ']' + r.Priority); show(n, s); }
    static void done() { System.assert(false, String.join(out, '\n')); }
    static List<ApptBundlePolicy> two() { List<ApptBundlePolicy> p = new List<ApptBundlePolicy>{pol(1), pol(2)}; insert p; return p; }
    // A name with a space at its end takes the trimmed name.
    @IsTest static void edgeText() {
        System.Savepoint sp = Database.setSavepoint();
        List<ApptBundlePolicy> p = two(); p[1].Name = 'same '; p[0].Name = 'same'; upd('edgeFirst', new List<ApptBundlePolicy>{p[1], p[0]}, false); Database.rollback(sp);
        p = two(); p[1].Name = 'same'; p[0].Name = 'same '; upd('edgeSecond', new List<ApptBundlePolicy>{p[1], p[0]}, false); Database.rollback(sp);
        p = two(); p[1].Name = 'same '; p[0].Name = 'same'; upd('edgeAll', new List<ApptBundlePolicy>{p[1], p[0]}, true); Database.rollback(sp);
        p = two(); p[1].Name = 'pol1 '; p[0].Name = 'pol2 '; upd('edgeSwap', new List<ApptBundlePolicy>{p[1], p[0]}, false);
        done();
    }
    // Undelete does not read the fields of the records it gets.
    @IsTest static void undeleteChanged() {
        ApptBundlePolicy a = pol(1); insert a; delete a; ApptBundlePolicy b = pol(1); insert b; delete b;
        b.Name = 'other'; b.Priority = 5; und('changed', new List<ApptBundlePolicy>{b, a});
        done();
    }
    // An after update trigger refuses one row of an exchange.
    static List<ApptBundlePolicy> refused() { List<ApptBundlePolicy> p = new List<ApptBundlePolicy>{pol(91), pol(92), pol(93)}; insert p; p[0].Priority = 92; p[1].Priority = 91; p[2].Priority = 94; return p; }
    @IsTest static void triggerUpdate() { upd('update', refused(), false); done(); }
    @IsTest static void triggerUpsert() { ups('upsert', refused(), false); done(); }
    @IsTest static void triggerUpsertNew() { List<ApptBundlePolicy> p = refused(); p.add(pol(95)); ups('upsertNew', p, false); done(); }
}

@IsTest
private class L2Bo {
    static List<String> out = new List<String>();
    static System.Savepoint sp;
    static ApptBundlePolicy pol(Integer p) { return new ApptBundlePolicy(Name = 'pol' + p, Priority = p); }
    static ApptBundlePolicy named(String n, Integer p) { return new ApptBundlePolicy(Name = n, Priority = p); }
    static void err(List<String> s, Integer i, Boolean ok, List<Database.Error> errors) {
        if (ok) { s.add(i + ':ok'); return; }
        for (Database.Error e : errors) s.add(i + ':' + e.getStatusCode() + ':' + e.getFields() + ':' + e.getMessage());
    }
    static void show(String n, List<String> s) { out.add(n + '=' + String.join(s, ' | ').replaceAll('\\b(?=\\w*\\d)[a-zA-Z0-9]{15}([A-Z0-5]{3})?\\b', '<id>')); }
    // Runs one statement, prints its results and the stored policies, and takes it back.
    static void go(String n, String op, List<ApptBundlePolicy> rows, Boolean all) {
        List<String> s = new List<String>(); Integer i = 0;
        try {
            if (op == 'ins') for (Database.SaveResult r : Database.insert(rows, all)) err(s, i++, r.isSuccess(), r.getErrors());
            if (op == 'upd') for (Database.SaveResult r : Database.update(rows, all)) err(s, i++, r.isSuccess(), r.getErrors());
            if (op == 'ups') for (Database.UpsertResult r : Database.upsert(rows, all)) err(s, i++, r.isSuccess(), r.getErrors());
            if (op == 'und') for (Database.UndeleteResult r : Database.undelete(rows, all)) err(s, i++, r.isSuccess(), r.getErrors());
        } catch (Exception e) { s.add(e.getTypeName() + ' ' + e.getMessage()); }
        s.add('rows'); for (ApptBundlePolicy r : [SELECT Name, Priority FROM ApptBundlePolicy ORDER BY Name, Priority]) s.add('[' + (r.Name.length() > 40 ? r.Name.length() + '' : r.Name) + ']' + r.Priority);
        show(n + (all ? ' all' : ''), s);
        if (sp != null) Database.rollback(sp);
    }
    static void done() { System.assert(false, String.join(out, '\n')); }
    static List<ApptBundlePolicy> stored(Integer n) { List<ApptBundlePolicy> p = new List<ApptBundlePolicy>(); for (Integer i = 1; i <= n; i++) p.add(pol(i)); insert p; return p; }
    static ApptBundlePolicy to(ApptBundlePolicy p, Integer priority) { p.Priority = priority; return p; }
    static ApptBundlePolicy bad(ApptBundlePolicy p) { p.LimitAmountOfBundleMembers = 1; return p; }
    static List<ApptBundlePolicy> l(ApptBundlePolicy a, ApptBundlePolicy b) { return new List<ApptBundlePolicy>{a, b}; }
    static ApptBundlePolicy as2(ApptBundlePolicy p, String n, Integer priority) { p.Name = n; p.Priority = priority; return p; }
    static List<ApptBundlePolicy> l(ApptBundlePolicy a, ApptBundlePolicy b, ApptBundlePolicy c) { return new List<ApptBundlePolicy>{a, b, c}; }
    @IsTest static void updatesTwoValues() {
        sp = Database.setSavepoint(); List<ApptBundlePolicy> p;
        for (Boolean all : new List<Boolean>{false, true}) for (String op : new List<String>{'upd', 'ups'}) {
            p = stored(3); go('updateBoth ' + op, op, l(as2(p[2], 'x', 9), as2(p[1], 'x', 9)), all);
            p = stored(3); go('updateTwo ' + op, op, l(as2(p[0], 'x', 1), as2(p[1], 'pol2', 9), as2(p[2], 'x', 9)), all);
            p = stored(3); go('updateBothStored ' + op, op, l(as2(p[1], 'pol1', 1), to(p[2], 8)), all);
        }
        for (Boolean all : new List<Boolean>{false, true}) {
            p = stored(1); go('newAndStoredBoth', 'ups', l(as2(p[0], 'n', 9), named('n', 9)), all);
            p = stored(1); go('newAndStoredName', 'ups', l(as2(p[0], 'n', 7), named('n', 9)), all);
            p = stored(2); go('newAndStoredTwo', 'ups', l(as2(p[0], 'n', 2), named('n', 9)), all);
            p = stored(2); go('newTakesNameUsed', 'ups', l(as2(p[0], 'x', 9), named('pol1', 2)), all);
        }
        done();
    }
}

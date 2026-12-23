@IsTest
private class L2By {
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
        s.add('events ' + String.join(L2BundleLog.events, ',')); L2BundleLog.events.clear();
        s.add('rows'); for (ApptBundlePolicy r : [SELECT Name, Priority FROM ApptBundlePolicy ORDER BY Name, Priority]) s.add('[' + (r.Name.length() > 40 ? r.Name.length() + '' : r.Name) + ']' + r.Priority);
        show(n + (all ? ' all' : ''), s);
        if (sp != null) Database.rollback(sp);
    }
    static void done() { System.assert(false, String.join(out, '\n')); }
    static List<ApptBundlePolicy> stored(Integer n) { L2BundleLog.off = true; List<ApptBundlePolicy> p = new List<ApptBundlePolicy>(); for (Integer i = 1; i <= n; i++) p.add(pol(i)); insert p; L2BundleLog.off = false; return p; }
    static ApptBundlePolicy to(ApptBundlePolicy p, Integer priority) { p.Priority = priority; return p; }
    static ApptBundlePolicy bad(ApptBundlePolicy p) { p.LimitAmountOfBundleMembers = 1; return p; }
    static List<ApptBundlePolicy> l(ApptBundlePolicy a, ApptBundlePolicy b) { return new List<ApptBundlePolicy>{a, b}; }
    static ApptBundlePolicy as2(ApptBundlePolicy p, String n, Integer priority) { p.Name = n; p.Priority = priority; return p; }
    static List<ApptBundlePolicy> l(ApptBundlePolicy a, ApptBundlePolicy b, ApptBundlePolicy c) { return new List<ApptBundlePolicy>{a, b, c}; }
    @IsTest static void events() {
        sp = Database.setSavepoint(); List<ApptBundlePolicy> p;
        for (Boolean all : new List<Boolean>{false, true}) {
            p = stored(1); go('mixed', 'ups', l(to(p[0], 5), named('n', 9)), all);
            p = stored(2); go('mixedTwo', 'ups', new List<ApptBundlePolicy>{to(p[0], 5), named('n', 9), to(p[1], 6), named('m', 8)}, all);
            p = stored(1); go('storedLosesToRefusedNew', 'ups', l(to(p[0], 5), named('noa1', 5)), all);
            p = stored(1); go('refusedNewStoredLoses', 'ups', l(named('noa1', 5), to(p[0], 5)), all);
            p = stored(1); go('refusedNewStoredBad', 'ups', l(bad(to(p[0], 5)), named('noa1', 6)), all);
            p = stored(1); go('refusedBeforeStoredNewUsed', 'ups', l(as2(p[0], 'nob1', 5), named('n', 1)), all);
            p = stored(1); go('refusedAfterStoredNewFree', 'ups', l(as2(p[0], 'noa1', 5), named('n', 9)), all);
            p = stored(1); go('newBadStoredFree', 'ups', l(to(p[0], 5), bad(named('n', 9))), all);
            go('refusedNewPair', 'ins', l(named('noa1', 1), named('n', 2)), all);
            p = stored(2); go('refusedPair', 'upd', l(as2(p[0], 'noa1', 5), to(p[1], 6)), all);
        }
        done();
    }
}

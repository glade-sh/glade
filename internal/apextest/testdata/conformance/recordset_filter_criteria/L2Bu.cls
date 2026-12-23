@IsTest
private class L2Bu {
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
    @IsTest static void twoValues() {
        sp = Database.setSavepoint(); List<ApptBundlePolicy> p;
        for (Boolean all : new List<Boolean>{false, true}) for (String op : new List<String>{'ins', 'ups'}) {
            go('bothOfOneNew ' + op, op, l(named('n', 1), named('n', 1)), all);
            go('twoNew ' + op, op, l(named('n', 1), named('m', 2), named('n', 2)), all);
            insert pol(1); go('nameStoredPriorityNew ' + op, op, l(named('n', 2), named('pol1', 2)), all);
            insert pol(1); go('nameNewPriorityStored ' + op, op, l(named('n', 2), named('n', 1)), all);
            insert pol(1); go('bothStored ' + op, op, l(named('n', 2), named('pol1', 1)), all);
            insert pol(1); insert pol(2); go('twoStored ' + op, op, l(named('n', 3), named('pol1', 2)), all);
            go('firstFailsBoth ' + op, op, l(bad(named('n', 1)), named('n', 1), named('n', 1)), all);
            go('threeBoth ' + op, op, l(named('n', 1), named('n', 1), named('n', 1)), all);
        }
        for (String op : new List<String>{'upd', 'ups'}) {
            p = stored(3); go('updateBoth ' + op, op, l(as2(p[2], 'x', 9), as2(p[1], 'x', 9)), false);
            p = stored(3); go('updateTwo ' + op, op, l(as2(p[0], 'x', 1), as2(p[1], 'pol2', 9), as2(p[2], 'x', 9)), false);
            p = stored(3); go('updateBothStored ' + op, op, l(as2(p[1], 'pol1', 1), to(p[2], 8)), false);
        }
        p = stored(1); go('newAndStoredBoth', 'ups', l(as2(p[0], 'n', 9), named('n', 9)), false);
        done();
    }
    static void single(String n, ApptBundlePolicy r) {
        List<String> s = new List<String>();
        try { Database.UpsertResult u = Database.upsert(r, false); err(s, 0, u.isSuccess(), u.getErrors()); } catch (Exception e) { s.add(e.getTypeName() + ' ' + e.getMessage()); }
        s.add('rows'); for (ApptBundlePolicy x : [SELECT Name, Priority FROM ApptBundlePolicy ORDER BY Name, Priority]) s.add('[' + x.Name + ']' + x.Priority);
        show(n, s); Database.rollback(sp);
    }
    @IsTest static void groups() {
        sp = Database.setSavepoint(); List<ApptBundlePolicy> p;
        single('singleNew', named('noa1', 1)); p = stored(1); single('singleStored', as2(p[0], 'noa1', 5)); p = stored(2); single('singleUsed', to(p[0], 2));
        p = stored(2); go('refusedNewThenChain', 'ups', l(to(p[1], 1), named('noa1', 5), to(p[0], 5)), false);
        p = stored(2); go('newThenRefusedStored', 'ups', l(as2(p[0], 'noa1', 5), to(p[1], 5), named('n', 9)), false);
        p = stored(2); go('newTakesOldOfRefused', 'ups', l(as2(p[0], 'noa1', 5), to(p[1], 1), named('n', 9)), false);
        p = stored(1); go('refusedNewPairThenStored', 'ups', l(named('noa1', 5), named('n', 5), to(p[0], 5)), false);
        go('refusedThree ins', 'ins', l(named('noa1', 1), named('n', 1), named('m', 1)), false);
        go('refusedThree ups', 'ups', l(named('noa1', 1), named('n', 1), named('m', 1)), false);
        p = stored(1); go('refusedBeforeNewThenStored', 'ups', l(named('nob1', 5), to(p[0], 5)), false);
        go('setBoth', 'ins', l(named('set1', 1), named('set1', 2)), false);
        p = stored(2); go('refusedNewThenLosers', 'ups', new List<ApptBundlePolicy>{named('noa1', 5), to(p[0], 6), to(p[1], 6)}, false);
        done();
    }
}

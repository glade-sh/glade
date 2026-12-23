@IsTest
private class L2Bx {
    static List<String> out = new List<String>();
    static System.Savepoint sp;
    static ApptBundlePolicy pol(Integer p) { return new ApptBundlePolicy(Name = 'pol' + p, Priority = p); }
    static ApptBundlePolicy named(String n, Integer p) { return new ApptBundlePolicy(Name = n, Priority = p); }
    static void err(List<String> s, Integer i, Boolean ok, List<Database.Error> errors) {
        if (ok) { s.add(i + ':ok'); return; }
        for (Database.Error e : errors) s.add(i + ':' + e.getStatusCode() + ':' + e.getFields() + ':' + e.getMessage());
    }
    static void show(String n, List<String> s) { out.add(n + '=' + String.join(s, ' | ').replaceAll('We can.t save this record because the .L2BundleFlow. process failed\\. Give your Salesforce admin these details\\. CANNOT_EXECUTE_FLOW_TRIGGER: This error occurred when the flow tried to update records: (.*?)\\. You can look up ExceptionCode values in the SOAP API Developer Guide\\.', 'FLOW($1)').replaceAll('\\b(?=\\w*\\d)[a-zA-Z0-9]{15}([A-Z0-5]{3})?\\b', '<id>')); }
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
    // L2BundleFlow turns Priority 700 into 1 after the save, L2BundleBefore 701 into 1 before it.
    static void table(Integer v) {
        sp = Database.setSavepoint(); List<ApptBundlePolicy> p;
        for (Boolean all : new List<Boolean>{false, true}) {
            go('free', 'ins', new List<ApptBundlePolicy>{named('n', v)}, all);
            insert pol(1); go('used', 'ins', new List<ApptBundlePolicy>{named('n', v)}, all);
            insert pol(1); go('used ups', 'ups', new List<ApptBundlePolicy>{named('n', v)}, all);
            p = stored(2); go('usedUpdate', 'upd', new List<ApptBundlePolicy>{to(p[1], v)}, all);
            p = stored(2); go('usedUpdate ups', 'ups', new List<ApptBundlePolicy>{to(p[1], v)}, all);
        }
        for (String op : new List<String>{'ins', 'ups'}) {
            go('newAndPlain ' + op, op, l(named('n', v), named('m', 1)), false);
            go('plainAndNew ' + op, op, l(named('m', 1), named('n', v)), false);
            go('newPair ' + op, op, l(named('n', v), named('m', v)), false);
        }
        for (String op : new List<String>{'upd', 'ups'}) {
            p = stored(2); go('takesGivenUp ' + op, op, l(to(p[0], 5), to(p[1], v)), false);
            p = stored(2); go('takesGivenUpFirst ' + op, op, l(to(p[1], v), to(p[0], 5)), false);
            p = stored(2); go('takesFailedGiveUp ' + op, op, l(to(p[1], v), bad(to(p[0], 5))), false);
            p = stored(3); p[0].Priority = 5; go('pairReversed ' + op, op, new List<ApptBundlePolicy>{to(p[2], v), to(p[1], v), p[0]}, false);
            p = stored(3); go('higherSetLowerPlain ' + op, op, new List<ApptBundlePolicy>{to(p[2], v), to(p[1], 1), to(p[0], 5)}, false);
            p = stored(2); go('swap ' + op, op, l(to(p[1], v), to(p[0], 2)), false);
        }
        done();
    }
    @IsTest static void afterSave() { table(700); }
    @IsTest static void beforeSave() { table(701); }
}

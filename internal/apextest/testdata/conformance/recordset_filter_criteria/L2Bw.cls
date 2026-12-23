@IsTest
private class L2Bw {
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
    @IsTest static void upsertNew() {
        sp = Database.setSavepoint(); ApptBundlePolicy a;
        for (Boolean all : new List<Boolean>{false, true}) {
            a = stored(1)[0]; go('newThenUpdateSame', 'ups', l(named('n', 7), to(a, 7)), all);
            a = stored(1)[0]; go('updateThenNewSame', 'ups', l(to(a, 7), named('n', 7)), all);
            a = stored(1)[0]; go('newTakesGivenUp', 'ups', l(named('n', 1), to(a, 5)), all);
            a = stored(1)[0]; go('givenUpThenNew', 'ups', l(to(a, 5), named('n', 1)), all);
            a = stored(1)[0]; go('newTakesFailedGiveUp', 'ups', l(named('n', 1), bad(to(a, 5))), all);
            a = stored(1)[0]; go('failedGiveUpThenNew', 'ups', l(bad(to(a, 5)), named('n', 1)), all);
            a = stored(1)[0]; go('failedNewThenUpdate', 'ups', l(bad(named('n', 7)), to(a, 7)), all);
            a = stored(1)[0]; go('updateThenFailedNew', 'ups', l(to(a, 7), bad(named('n', 7))), all);
            go('newPair', 'ups', l(named('n', 1), named('m', 1)), all);
            go('newPairFirstFails', 'ups', l(bad(named('n', 1)), named('m', 1)), all);
            go('insertPairFirstFails', 'ins', l(bad(named('n', 1)), named('m', 1)), all);
        }
        done();
    }
    @IsTest static void updates() {
        sp = Database.setSavepoint(); List<ApptBundlePolicy> p;
        p = stored(3); p[0].Priority = 9; p[1].Priority = 9; p[1].Name = 'x'; p[2].Name = 'x'; go('loserHoldsOther', 'upd', new List<ApptBundlePolicy>{p[2], p[1], p[0]}, false);
        p = stored(3); p[0].Priority = 9; p[1].Priority = 9; p[1].Name = 'x'; p[2].Name = 'x'; go('loserHoldsOtherOrdered', 'upd', p, false);
        p = stored(3); p[0].Name = 'x'; p[1].Priority = 9; p[1].Name = 'x'; p[2].Priority = 9; go('loserFreesOther', 'upd', p, false);
        p = stored(3); p[0].Priority = 2; p[1].Priority = 3; p[2].Priority = 1; go('rotate', 'upd', p, false);
        p = stored(3); p[0].Priority = 2; bad(p[1]).Priority = 3; p[2].Priority = 1; go('rotateMiddleFails', 'upd', p, false);
        p = stored(3); p[0].Priority = 2; p[1].Priority = 3; p[2].Priority = 1; go('rotate', 'ups', p, true);
        p = stored(3); p[0].Priority = 5; p[1].Priority = 5; p[2].Priority = 5; go('three', 'upd', new List<ApptBundlePolicy>{p[2], p[0], p[1]}, false);
        p = stored(3); bad(p[0]).Priority = 5; p[1].Priority = 5; p[2].Priority = 5; go('threeLowestFails', 'upd', new List<ApptBundlePolicy>{p[2], p[0], p[1]}, false);
        p = stored(3); p[0].Priority = 5; p[1].Priority = 5; p[2].Priority = 2; go('loserKeeps', 'upd', new List<ApptBundlePolicy>{p[2], p[1], p[0]}, false);
        p = stored(2); p[0].Priority = 2; p[1].Priority = 1; go('swap', 'ups', p, false);
        p = stored(2); p[0].Priority = 2; p[1].Priority = 1; go('swap', 'ups', p, true);
        p = stored(2); p[0].Priority = 2; bad(p[1]).Priority = 1; go('swapFails', 'ups', p, false);
        p = stored(2); update to(p[0], 9); update to(p[1], 1); go('swapThreeStatements', 'upd', new List<ApptBundlePolicy>{to(p[0], 2)}, false);
        p = stored(2); go('swapOneOfTwo', 'upd', new List<ApptBundlePolicy>{to(p[0], 2)}, false);
        p = stored(2); p[0].Priority = null; p[1].Priority = null; go('nulls', 'upd', p, false);
        go('nullsNew', 'ins', l(named('n', null), named('m', null)), false);
        go('sameNameNew', 'ins', l(named('n', 1), named('N', 2)), false);
        Database.DMLOptions o = new Database.DMLOptions(); o.allowFieldTruncation = true; o.optAllOrNone = false;
        p = stored(2); p[0].Name = 'a'.repeat(255) + 'x'; p[1].Name = 'a'.repeat(255) + 'y'; p[0].setOptions(o); p[1].setOptions(o); go('truncated', 'upd', l(p[1], p[0]), false);
        done();
    }
    static List<ApptBundlePolicy> gone(Integer n) { List<ApptBundlePolicy> d = new List<ApptBundlePolicy>(); for (Integer i = 0; i < n; i++) { ApptBundlePolicy a = pol(1); insert a; delete a; d.add(a); } return d; }
    @IsTest static void undeletes() {
        sp = Database.setSavepoint(); List<ApptBundlePolicy> d;
        for (Boolean all : new List<Boolean>{false, true}) {
            d = gone(2); go('restoreTwo', 'und', d, all);
            d = gone(2); go('restoreTwoReversed', 'und', l(d[1], d[0]), all);
            d = gone(1); insert pol(1); go('restoreUsed', 'und', d, all);
            d = gone(1); insert named('n', 1); go('restorePriorityUsed', 'und', d, all);
        }
        done();
    }
    static void config(String n, String op, List<ApptBundleConfig> rows, Boolean all) {
        List<String> s = new List<String>(); Integer i = 0;
        try {
            if (op == 'ins') for (Database.SaveResult r : Database.insert(rows, all)) err(s, i++, r.isSuccess(), r.getErrors());
            if (op == 'ups') for (Database.UpsertResult r : Database.upsert(rows, all)) err(s, i++, r.isSuccess(), r.getErrors());
            if (op == 'und') for (Database.UndeleteResult r : Database.undelete(rows, all)) err(s, i++, r.isSuccess(), r.getErrors());
        } catch (Exception e) { s.add(e.getTypeName() + ' ' + e.getMessage()); }
        s.add('rows ' + [SELECT COUNT() FROM ApptBundleConfig]); show(n + (all ? ' all' : ''), s); Database.rollback(sp);
    }
    @IsTest static void configs() {
        sp = Database.setSavepoint();
        for (Boolean all : new List<Boolean>{false, true}) {
            config('insertTwo', 'ins', new List<ApptBundleConfig>{new ApptBundleConfig(Name = 'a'), new ApptBundleConfig(Name = 'b')}, all);
            config('upsertTwo', 'ups', new List<ApptBundleConfig>{new ApptBundleConfig(Name = 'a'), new ApptBundleConfig(Name = 'b')}, all);
            ApptBundleConfig c = new ApptBundleConfig(Name = 'a'); insert c;
            config('upsertStoredAndNew', 'ups', new List<ApptBundleConfig>{c, new ApptBundleConfig(Name = 'b')}, all);
            List<ApptBundleConfig> two = new List<ApptBundleConfig>{new ApptBundleConfig(Name = 'a'), new ApptBundleConfig(Name = 'b')}; insert two; delete two;
            config('restoreTwo', 'und', two, all);
            two = new List<ApptBundleConfig>{new ApptBundleConfig(Name = 'a'), new ApptBundleConfig(Name = 'b')}; insert two; delete two[0];
            config('restoreSecond', 'und', new List<ApptBundleConfig>{two[0]}, all);
        }
        done();
    }
    // L2BundleAct: 'set*' gets Priority 7 before the save; 'nob*' is refused before it, 'noa*' after it, 'nou*' after a restore.
    @IsTest static void beforeTrigger() {
        sp = Database.setSavepoint(); List<ApptBundlePolicy> p;
        insert pol(7); go('setUsed', 'ins', new List<ApptBundlePolicy>{named('set1', 1)}, false);
        go('setPair', 'ins', l(named('set1', 1), named('set2', 2)), false);
        go('setPair', 'ups', l(named('set1', 1), named('set2', 2)), true);
        p = stored(2); insert pol(7); p[0].Name = 'set1'; go('setUpdateUsed', 'upd', p, false);
        p = stored(2); p[0].Name = 'set1'; p[1].Name = 'set2'; go('setUpdatePair', 'upd', l(p[1], p[0]), false);
        p = stored(2); p[0].Name = 'set1'; p[1].Priority = 1; go('setGivesUp', 'upd', l(p[1], p[0]), false);
        p = stored(1); ApptBundlePolicy seven = pol(7); insert seven; p[0].Name = 'set1'; seven.Priority = 1; go('setSwap', 'upd', l(p[0], seven), false);
        p = stored(2); p[0].Priority = 2; p[1].Priority = 1; p[1].Name = 'nob2'; go('refusedSwap', 'upd', p, false);
        p = stored(2); p[0].Priority = 2; p[1].Priority = 1; p[1].Name = 'nob2'; go('refusedSwap', 'ups', p, false);
        go('refusedNew', 'ins', l(named('nob1', 1), named('n', 1)), false);
        go('refusedNew', 'ups', l(named('nob1', 1), named('n', 1)), false);
        done();
    }
    @IsTest static void afterTrigger() {
        sp = Database.setSavepoint(); List<ApptBundlePolicy> p;
        for (Boolean all : new List<Boolean>{false, true}) {
            go('oneNew ins', 'ins', new List<ApptBundlePolicy>{named('noa1', 1)}, all);
            go('oneNew ups', 'ups', new List<ApptBundlePolicy>{named('noa1', 1)}, all);
            p = stored(1); p[0].Name = 'noa1'; go('oneStored upd', 'upd', p, all);
            p = stored(1); p[0].Name = 'noa1'; go('oneStored ups', 'ups', p, all);
        }
        for (String op : new List<String>{'ins', 'ups'}) {
            go('refusedThenNew ' + op, op, l(named('noa1', 1), named('n', 1)), false);
            go('newThenRefused ' + op, op, l(named('n', 1), named('noa1', 1)), false);
            go('refusedAndOther ' + op, op, l(named('noa1', 1), named('n', 2)), false);
        }
        for (String op : new List<String>{'upd', 'ups'}) {
            p = stored(2); p[0].Priority = 2; p[1].Priority = 1; p[1].Name = 'noa2'; go('refusedSwap ' + op, op, p, false);
            p = stored(2); p[0].Priority = 5; p[0].Name = 'noa1'; p[1].Priority = 5; go('refusedWinner ' + op, op, p, false);
            p = stored(2); p[0].Priority = 5; p[1].Priority = 5; p[1].Name = 'noa2'; go('refusedLoser ' + op, op, p, false);
            p = stored(3); p[0].Name = 'noa1'; p[0].Priority = 9; p[1].Priority = 1; p[2].Priority = 2; go('refusedChain ' + op, op, p, false);
        }
        p = stored(1); p[0].Name = 'noa1'; p[0].Priority = 5; go('newTakesRefused', 'ups', l(named('n', 1), p[0]), false);
        p = stored(1); go('refusedNewThenStored', 'ups', l(named('noa1', 5), to(p[0], 5)), false);
        ApptBundlePolicy a = named('nou1', 1); insert a; delete a; ApptBundlePolicy b = named('n', 1); insert b; delete b;
        go('refusedRestore', 'und', l(a, b), false);
        done();
    }
}

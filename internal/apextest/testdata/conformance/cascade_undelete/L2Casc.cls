@IsTest
private class L2Casc {
    static List<String> out = new List<String>();
    static String mask(String s) { return s == null ? 'null' : s.replaceAll('\\b[a-zA-Z0-9]{15}([A-Z0-5]{3})?\\b', '<id>'); }
    static void done() { System.assert(false, String.join(out, '\n')); }
    static SObject make(String n, Map<String, Object> v) {
        Schema.SObjectType t = Schema.getGlobalDescribe().get(n);
        if (t == null) { out.add(n + ' absent'); return null; }
        SObject s = t.newSObject();
        for (String k : v.keySet()) {
            try { s.put(k, v.get(k)); } catch (Exception e) { out.add(n + '.' + k + ' put ' + mask(e.getMessage())); }
        }
        Database.SaveResult r = Database.insert(s, false);
        if (!r.isSuccess()) { out.add(n + ' insert ' + r.getErrors()[0].getStatusCode() + ':' + mask(r.getErrors()[0].getMessage())); return null; }
        return s;
    }
    static String live(String n) {
        try {
            return n + ' ' + Database.query('SELECT Id FROM ' + n).size() + '/' + Database.query('SELECT Id FROM ' + n + ' WHERE IsDeleted = true ALL ROWS').size();
        } catch (Exception e) { return n + ' ' + mask(e.getMessage()); }
    }
    static void state(String label, List<String> names) {
        List<String> r = new List<String>();
        for (String n : names) r.add(live(n));
        out.add(label + ': ' + String.join(r, ', '));
    }
    static void del(String label, List<SObject> rows) {
        try {
            List<String> r = new List<String>(); Integer before = Limits.getDmlRows();
            for (Database.DeleteResult x : Database.delete(rows, false)) r.add(x.isSuccess() ? 'ok' : x.getErrors()[0].getStatusCode() + ':' + mask(x.getErrors()[0].getMessage()));
            out.add(label + '=' + String.join(r, ' | ') + ' rows=' + (Limits.getDmlRows() - before));
        } catch (Exception e) { out.add(label + '=' + e.getTypeName() + ' ' + mask(e.getMessage())); }
    }
    static void undel(String label, List<SObject> rows) {
        try {
            List<Id> ids = new List<Id>(); for (SObject s : rows) ids.add(s.Id);
            List<String> r = new List<String>(); Integer before = Limits.getDmlRows();
            for (Database.UndeleteResult x : Database.undelete(ids, false)) r.add(x.isSuccess() ? 'ok' : x.getErrors()[0].getStatusCode() + ':' + mask(x.getErrors()[0].getMessage()));
            out.add(label + '=' + String.join(r, ' | ') + ' rows=' + (Limits.getDmlRows() - before));
        } catch (Exception e) { out.add(label + '=' + e.getTypeName() + ' ' + mask(e.getMessage())); }
    }
    static final List<String> PN = new List<String>{'Account', 'AccountPartner'};
    static List<Account> pair() {
        Account a = new Account(Name = 'a'), b = new Account(Name = 'b'); insert new List<Account>{a, b};
        make('AccountPartner', new Map<String, Object>{'AccountFromId' => a.Id, 'AccountToId' => b.Id, 'Role' => 'Agency'});
        state('made', PN);
        return new List<Account>{a, b};
    }
    @IsTest static void p1() { List<Account> x = pair(); del('d ab', x); state('gone', PN); undel('u ab', x); state('back', PN); done(); }
    @IsTest static void p2() { List<Account> x = pair(); del('d ab', x); undel('u ba', new List<Account>{x[1], x[0]}); state('back', PN); done(); }
    @IsTest static void p3() { List<Account> x = pair(); del('d ab', x); undel('u a', new List<Account>{x[0]}); state('a', PN); undel('u b', new List<Account>{x[1]}); state('b', PN); done(); }
    @IsTest static void p4() { List<Account> x = pair(); del('d ab', x); undel('u b', new List<Account>{x[1]}); state('b', PN); undel('u a', new List<Account>{x[0]}); state('a', PN); done(); }
    @IsTest static void p5() { List<Account> x = pair(); del('d a', new List<Account>{x[0]}); del('d b', new List<Account>{x[1]}); state('gone', PN); undel('u a', new List<Account>{x[0]}); state('a', PN); undel('u b', new List<Account>{x[1]}); state('b', PN); done(); }
    @IsTest static void p6() { List<Account> x = pair(); del('d a', new List<Account>{x[0]}); del('d b', new List<Account>{x[1]}); undel('u b', new List<Account>{x[1]}); state('b', PN); undel('u a', new List<Account>{x[0]}); state('a', PN); done(); }
    @IsTest static void p7() { List<Account> x = pair(); del('d a', new List<Account>{x[0]}); del('d b', new List<Account>{x[1]}); undel('u ab', x); state('back', PN); done(); }
    @IsTest static void p8() { List<Account> x = pair(); del('d b', new List<Account>{x[1]}); state('b gone', PN); undel('u b', new List<Account>{x[1]}); state('back', PN); done(); }
    @IsTest static void p9() { List<Account> x = pair(); del('d ba', new List<Account>{x[1], x[0]}); undel('u ab', x); state('back', PN); done(); }

    static final List<String> WN = new List<String>{'WorkOrder', 'WorkOrderLineItem', 'WorkPlan', 'WorkStep'};
    static Map<String, SObject> work() {
        Map<String, SObject> m = new Map<String, SObject>();
        m.put('o', make('WorkOrder', new Map<String, Object>{'Subject' => 'o'}));
        m.put('l', make('WorkOrderLineItem', new Map<String, Object>{'WorkOrderId' => m.get('o').Id}));
        SObject p = make('WorkPlan', new Map<String, Object>{'Name' => 'p', 'ParentRecordId' => m.get('o').Id, 'WorkOrderId' => m.get('o').Id});
        if (p == null) { state('made', WN); done(); }
        m.put('p', p);
        m.put('s1', make('WorkStep', new Map<String, Object>{'Name' => 's1', 'WorkPlanId' => p.Id, 'ParentRecordId' => m.get('o').Id, 'WorkOrderId' => m.get('o').Id, 'ExecutionOrder' => 1}));
        m.put('s2', make('WorkStep', new Map<String, Object>{'Name' => 's2', 'WorkPlanId' => p.Id, 'ParentRecordId' => m.get('o').Id, 'WorkOrderId' => m.get('o').Id, 'ExecutionOrder' => 2}));
        state('made', WN);
        return m;
    }
    @IsTest static void w1() { Map<String, SObject> m = work(); List<SObject> o = new List<SObject>{m.get('o')}; del('d order', o); state('gone', WN); undel('u order', o); state('back', WN); done(); }
    @IsTest static void w2() { Map<String, SObject> m = work(); List<SObject> o = new List<SObject>{m.get('p')}; del('d plan', o); state('gone', WN); undel('u plan', o); state('back', WN); done(); }
    @IsTest static void w3() {
        Map<String, SObject> m = work(); List<SObject> s = new List<SObject>{m.get('s1')}, o = new List<SObject>{m.get('o')};
        if (s[0] == null) done();
        del('d step', s); state('step gone', WN); del('d order', o); state('gone', WN); undel('u order', o); state('back', WN); undel('u step', s); state('step back', WN); done();
    }
    @IsTest static void w4() {
        Map<String, SObject> m = work(); List<SObject> p = new List<SObject>{m.get('p')}, o = new List<SObject>{m.get('o')};
        del('d plan', p); del('d order', o); undel('u order', o); state('order back', WN); undel('u plan', p); state('plan back', WN); done();
    }
    @IsTest static void w5() {
        SObject o = make('WorkOrder', new Map<String, Object>{'Subject' => 'o'});
        SObject l = make('WorkOrderLineItem', new Map<String, Object>{'WorkOrderId' => o.Id});
        SObject p = make('WorkPlan', new Map<String, Object>{'Name' => 'p', 'ParentRecordId' => l.Id, 'WorkOrderId' => o.Id, 'WorkOrderLineItemId' => l.Id});
        if (p != null) make('WorkStep', new Map<String, Object>{'Name' => 's', 'WorkPlanId' => p.Id, 'ParentRecordId' => l.Id, 'WorkOrderId' => o.Id, 'WorkOrderLineItemId' => l.Id, 'ExecutionOrder' => 1});
        state('made', WN); del('d line', new List<SObject>{l}); state('line gone', WN); undel('u line', new List<SObject>{l}); state('line back', WN);
        del('d order', new List<SObject>{o}); state('gone', WN); undel('u order', new List<SObject>{o}); state('back', WN); done();
    }
    @IsTest static void w6() {
        Map<String, SObject> m = work(); List<SObject> o = new List<SObject>{m.get('o')}, s = new List<SObject>{m.get('s1')}, p = new List<SObject>{m.get('p')};
        del('d order', o); undel('u plan alone', p); state('plan', WN); if (s[0] != null) undel('u step alone', s); state('step', WN); done();
    }
}

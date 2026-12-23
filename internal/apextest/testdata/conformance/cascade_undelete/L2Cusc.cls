@IsTest
private class L2Cusc {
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
    static final List<String> NN = new List<String>{'LcM__c', 'LcN__c', 'LcJ__c', 'LcD__c', 'LcG__c'};
    static List<SObject> two(String kind) {
        SObject a = make('LcM__c', new Map<String, Object>{'Name' => 'a'});
        SObject b = make('LcN__c', new Map<String, Object>{'Name' => 'b'});
        make(kind, new Map<String, Object>{'Name' => 'j', 'M__c' => a.Id, 'N__c' => b.Id});
        state('made', NN);
        return new List<SObject>{a, b};
    }
    static List<SObject> x;
    static void step(String s) {
        List<SObject> rows = new List<SObject>();
        for (String c : s.substring(2).split('')) rows.add(x[c == 'a' ? 0 : c == 'b' ? 1 : c == 'c' ? 2 : 3]);
        if (s.startsWith('d')) del(s, rows); else undel(s, rows);
        state(s, NN);
    }
    static void walk(List<String> steps) { for (String s : steps) step(s); done(); }
    @IsTest static void j1() { x = two('LcJ__c'); walk(new List<String>{'d ab', 'u ab'}); }
    @IsTest static void j2() { x = two('LcJ__c'); walk(new List<String>{'d ab', 'u ba'}); }
    @IsTest static void j3() { x = two('LcJ__c'); walk(new List<String>{'d ab', 'u a', 'u b'}); }
    @IsTest static void j4() { x = two('LcJ__c'); walk(new List<String>{'d ab', 'u b', 'u a'}); }
    @IsTest static void j5() { x = two('LcJ__c'); walk(new List<String>{'d a', 'd b', 'u a', 'u b'}); }
    @IsTest static void j6() { x = two('LcJ__c'); walk(new List<String>{'d a', 'd b', 'u b', 'u a'}); }
    @IsTest static void j7() { x = two('LcJ__c'); walk(new List<String>{'d a', 'd b', 'u ab'}); }
    @IsTest static void j8() { x = two('LcJ__c'); walk(new List<String>{'d a', 'u a'}); }
    @IsTest static void j9() { x = two('LcJ__c'); walk(new List<String>{'d b', 'u b'}); }
    @IsTest static void j10() { x = two('LcJ__c'); walk(new List<String>{'d ba', 'u ab'}); }
    static void chain() {
        SObject m = make('LcM__c', new Map<String, Object>{'Name' => 'a'});
        SObject d = make('LcD__c', new Map<String, Object>{'Name' => 'b', 'M__c' => m.Id});
        SObject g = make('LcG__c', new Map<String, Object>{'Name' => 'c', 'D__c' => d.Id});
        x = new List<SObject>{m, d, g}; state('made', NN);
    }
    @IsTest static void c1() { chain(); walk(new List<String>{'d a', 'u a'}); }
    @IsTest static void c2() { chain(); walk(new List<String>{'d b', 'd a', 'u a', 'u b'}); }
    @IsTest static void c3() { chain(); walk(new List<String>{'d b', 'd a', 'u b', 'u a'}); }
    @IsTest static void c4() { chain(); walk(new List<String>{'d c', 'd a', 'u a', 'u c'}); }
    @IsTest static void c5() { chain(); walk(new List<String>{'d c', 'd b', 'u b', 'u c'}); }
    @IsTest static void c6() { chain(); walk(new List<String>{'d a', 'u b', 'u c'}); }
    @IsTest static void c7() { chain(); walk(new List<String>{'d ab', 'u a'}); }
    @IsTest static void c8() { chain(); walk(new List<String>{'d ba', 'u a', 'u b'}); }
    @IsTest static void c9() { chain(); walk(new List<String>{'d c', 'd b', 'd a', 'u a', 'u b', 'u c'}); }
    @IsTest static void c10() { chain(); walk(new List<String>{'d cba', 'u abc'}); }
    static void crm() {
        Account a = new Account(Name = 'a'); insert a; Contact c = new Contact(LastName = 'c', AccountId = a.Id); insert c;
        Opportunity o = new Opportunity(Name = 'o', AccountId = a.Id, StageName = 'Prospecting', CloseDate = Date.today()); insert o;
        OpportunityContactRole r = new OpportunityContactRole(OpportunityId = o.Id, ContactId = c.Id); insert r;
        x = new List<SObject>{a, c, o}; NN.clear(); NN.addAll(new List<String>{'Account', 'Contact', 'Opportunity', 'OpportunityContactRole'}); state('made', NN);
    }
    @IsTest static void r1() { crm(); walk(new List<String>{'d a', 'u a'}); }
    @IsTest static void r2() { crm(); walk(new List<String>{'d b', 'd a', 'u a', 'u b'}); }
    @IsTest static void r3() { crm(); walk(new List<String>{'d b', 'd a', 'u b'}); }
    @IsTest static void r4() { crm(); walk(new List<String>{'d c', 'd b', 'u c', 'u b'}); }
    @IsTest static void r5() { crm(); walk(new List<String>{'d c', 'd b', 'u b', 'u c'}); }
    @IsTest static void r6() { crm(); walk(new List<String>{'d bc', 'u bc'}); }
    @IsTest static void r7() { crm(); walk(new List<String>{'d b', 'd c', 'u b', 'u c'}); }
    @IsTest static void r8() { crm(); walk(new List<String>{'d c', 'd a', 'u a', 'u c'}); }
    static void line() {
        SObject o = make('WorkOrder', new Map<String, Object>{'Subject' => 'o'});
        SObject l = make('WorkOrderLineItem', new Map<String, Object>{'WorkOrderId' => o.Id});
        SObject p = make('WorkPlan', new Map<String, Object>{'Name' => 'p', 'ParentRecordId' => l.Id, 'WorkOrderId' => o.Id, 'WorkOrderLineItemId' => l.Id});
        SObject s = p == null ? null : make('WorkStep', new Map<String, Object>{'Name' => 's', 'WorkPlanId' => p.Id, 'ExecutionOrder' => 1});
        x = new List<SObject>{o, l, p, s}; NN.clear(); NN.addAll(new List<String>{'WorkOrder', 'WorkOrderLineItem', 'WorkPlan', 'WorkStep'}); state('made', NN);
    }
    @IsTest static void l1() { line(); walk(new List<String>{'d b', 'd a', 'u a', 'u b'}); }
    @IsTest static void l2() { line(); walk(new List<String>{'d b', 'd a', 'u b', 'u a'}); }
    @IsTest static void l3() { line(); walk(new List<String>{'d ab', 'u a'}); }
    @IsTest static void l4() { line(); walk(new List<String>{'d ba', 'u a', 'u b'}); }
    @IsTest static void l5() { line(); walk(new List<String>{'d ba', 'u ab'}); }
    @IsTest static void l6() { line(); walk(new List<String>{'d c', 'd b', 'd a', 'u a', 'u b', 'u c'}); }
    @IsTest static void l7() { line(); walk(new List<String>{'d d', 'd c', 'u c', 'u d'}); }
}

@IsTest
private class CasRows {
    static List<String> lines = new List<String>();
    static void done() { System.assert(false, 'ROWS\n' + String.join(lines, '\n')); }
    static void note(String label, String objects) { lines.add(label + ': ' + CasLog.state(objects)); }
    static SObject make(String name, SObject row) { row.put('Name', name); insert row; CasLog.names.put(row.Id, name); return row; }
    static CasParent__c parent(String name) { return (CasParent__c) make(name, new CasParent__c()); }
    static CasA__c a(String name, CasParent__c p) { return (CasA__c) make(name, new CasA__c(Parent__c = p.Id)); }
    static CasB__c b(String name, CasParent__c p) { return (CasB__c) make(name, new CasB__c(Parent__c = p.Id)); }
    static CasC__c c(String name, CasParent__c p) { return (CasC__c) make(name, new CasC__c(Parent__c = p.Id)); }
    static CasG__c g(String name, CasA__c a) { return (CasG__c) make(name, new CasG__c(A__c = a.Id)); }
    static void drop(String label, List<SObject> rows) {
        List<String> all = new List<String>();
        for (Database.DeleteResult r : Database.delete(rows, false)) { all.add(r.isSuccess() ? 'ok' : r.getErrors()[0].getStatusCode().name() + ' ' + r.getErrors()[0].getMessage().trim().replaceAll('[a-zA-Z0-9]{15,18}', 'ID')); }
        lines.add(label + ' delete: ' + String.join(all, ' '));
    }
    static void back(String label, List<SObject> rows) {
        List<String> all = new List<String>();
        for (Database.UndeleteResult r : Database.undelete(rows, false)) { all.add(r.isSuccess() ? 'ok' : r.getErrors()[0].getStatusCode().name() + ' ' + r.getErrors()[0].getMessage().trim().replaceAll('[a-zA-Z0-9]{15,18}', 'ID')); }
        lines.add(label + ' undelete: ' + String.join(all, ' '));
    }
    static void three(Boolean reverse) {
        CasParent__c p = parent('p'); CasA__c a; CasB__c b; CasC__c c;
        if (reverse) { c = c('c', p); b = b('b', p); a = a('a', p); } else { a = a('a', p); b = b('b', p); c = c('c', p); }
        a.ToB__c = b.Id; a.ToC__c = c.Id; b.ToA__c = a.Id; b.ToC__c = c.Id; c.ToA__c = a.Id; c.ToB__c = b.Id; update a; update b; update c;
        String all = 'CasA__c CasB__c CasC__c'; note('made', all);
        delete p; note('deleted', all);
        lines.add('found: ' + [SELECT COUNT() FROM CasA__c WHERE ToB__c = :b.Id ALL ROWS] + ' ' + [SELECT COUNT() FROM CasB__c WHERE ToA__c = :a.Id ALL ROWS] + ' ' + [SELECT COUNT() FROM CasC__c WHERE ToA__c = :a.Id ALL ROWS] + ' empty ' + [SELECT COUNT() FROM CasA__c WHERE ToB__c = null ALL ROWS] + ' by parent ' + [SELECT COUNT() FROM CasA__c WHERE Parent__c = :p.Id ALL ROWS]);
        undelete p; note('undeleted', all);
        delete p; note('deleted again', all); done();
    }
    @IsTest static void crossed() { three(false); }
    @IsTest static void crossedMadeInReverse() { three(true); }
    @IsTest static void sameObject() {
        CasParent__c p = parent('p'); CasA__c a1 = a('a1', p), a2 = a('a2', p), a3 = a('a3', p), a4 = a('a4', p);
        a1.ToA__c = a2.Id; a2.ToA__c = a1.Id; a3.ToA__c = a4.Id; update new List<CasA__c>{ a1, a2, a3 };
        try { a4.ToA__c = a4.Id; update a4; } catch (DmlException e) { lines.add('itself: ' + e.getDmlType(0)); }
        note('made', 'CasA__c'); delete p; note('deleted', 'CasA__c'); undelete p; note('undeleted', 'CasA__c'); done();
    }
    @IsTest static void sameObjectDirect() {
        CasParent__c p = parent('p'); CasA__c a1 = a('a1', p), a2 = a('a2', p); a1.ToA__c = a2.Id; a2.ToA__c = a1.Id; update new List<CasA__c>{ a1, a2 };
        delete new List<CasA__c>{ a1, a2 }; note('deleted', 'CasA__c'); undelete new List<CasA__c>{ a1, a2 }; note('undeleted', 'CasA__c');
        delete new List<CasA__c>{ a2, a1 }; note('deleted reversed', 'CasA__c'); undelete new List<CasA__c>{ a1, a2 }; note('undeleted again', 'CasA__c'); done();
    }
    @IsTest static void oneAfterTheOther() {
        CasParent__c p = parent('p'); CasA__c a = a('a', p); CasB__c b = b('b', p); a.ToB__c = b.Id; update a; b.ToA__c = a.Id; update b;
        delete a; note('a deleted', 'CasA__c CasB__c'); delete b; note('b deleted', 'CasA__c CasB__c');
        undelete b; note('b back', 'CasA__c CasB__c'); undelete a; note('a back', 'CasA__c CasB__c'); done();
    }
    @IsTest static void onlyTarget() {
        CasParent__c p = parent('p'); CasA__c a = a('a', p); CasB__c b = b('b', p); b.ToA__c = a.Id; update b;
        delete a; note('deleted', 'CasA__c CasB__c'); undelete a; note('undeleted', 'CasA__c CasB__c'); done();
    }
    @IsTest static void changedMeanwhile() {
        CasParent__c p = parent('p'); CasA__c a = a('a', p), other = a('other', p); CasB__c b1 = b('b1', p), b2 = b('b2', p), b3 = b('b3', p), b4 = b('b4', p);
        for (CasB__c b : new List<CasB__c>{ b1, b2, b3, b4 }) { b.ToA__c = a.Id; update b; }
        delete a; note('deleted', 'CasB__c');
        update new CasB__c(Id = b1.Id, ToA__c = other.Id); update new CasB__c(Id = b2.Id, ToA__c = null); update new CasB__c(Id = b3.Id, ToC__c = null, Name = 'b3'); note('changed', 'CasB__c');
        undelete a; note('undeleted', 'CasB__c'); done();
    }
    @IsTest static void savedWhileTargetDeleted() {
        CasParent__c p = parent('p'); CasA__c a = a('a', p); CasB__c b = b('b', p); delete a;
        try { update new CasB__c(Id = b.Id, ToA__c = a.Id); lines.add('update: saved'); } catch (DmlException e) { lines.add('update: ' + e.getDmlType(0) + ' ' + e.getDmlMessage(0).replaceAll('[a-zA-Z0-9]{15,18}', 'ID')); }
        note('after', 'CasB__c'); done();
    }
    @IsTest static void mixedList() {
        CasParent__c p = parent('p'); CasA__c a = a('a', p); CasB__c b = b('b', p); a.ToB__c = b.Id; update a; b.ToA__c = a.Id; update b;
        delete new List<SObject>{ a, b }; note('deleted', 'CasA__c CasB__c'); undelete new List<SObject>{ a, b }; note('undeleted', 'CasA__c CasB__c');
        delete new List<SObject>{ b, a }; note('deleted reversed', 'CasA__c CasB__c'); done();
    }
    static void levels(Boolean direct) {
        CasParent__c p = parent('p'); CasA__c a = a('a', p), a2 = a('a2', p); CasB__c b = b('b', p); CasG__c g = g('g', a), g2 = g('g2', a2);
        g.ToA__c = a2.Id; g.ToB__c = b.Id; g.ToG__c = g2.Id; g2.ToG__c = g.Id; g2.ToA__c = a2.Id; update new List<CasG__c>{ g, g2 }; a.ToG__c = g.Id; a2.ToG__c = g.Id; update new List<CasA__c>{ a, a2 }; b.ToG__c = g.Id; update b;
        String all = 'CasA__c CasB__c CasG__c'; note('made', all);
        if (direct) { delete a; note('a deleted', all); undelete a; note('a back', all); }
        else { delete p; note('deleted', all); undelete p; note('undeleted', all); }
        done();
    }
    @IsTest static void threeLevels() { levels(false); }
    @IsTest static void middleOfThree() { levels(true); }
    @IsTest static void fromOutside() {
        CasParent__c p = parent('p'); CasA__c a = a('a', p); make('o', new CasOut__c(ToA__c = a.Id, ToParent__c = p.Id));
        note('made', 'CasOut__c'); delete p; note('deleted', 'CasOut__c'); undelete p; note('undeleted', 'CasOut__c'); done();
    }
    @IsTest static void twoParents() {
        CasParent__c p1 = parent('p1'), p2 = parent('p2'); CasA__c a = a('a', p1), a2 = a('a2', p2); CasB__c b = b('b', p2);
        a.ToB__c = b.Id; a.ToA__c = a2.Id; a2.ToA__c = a.Id; update new List<CasA__c>{ a, a2 }; b.ToA__c = a.Id; update b;
        String all = 'CasA__c CasB__c';
        delete new List<CasParent__c>{ p1, p2 }; note('deleted', all); undelete new List<CasParent__c>{ p1, p2 }; note('undeleted', all);
        delete new List<CasParent__c>{ p2, p1 }; note('deleted reversed', all); undelete new List<CasParent__c>{ p2, p1 }; note('undeleted reversed', all);
        delete p1; note('first', all); delete p2; note('second', all); undelete p1; note('first back', all); undelete p2; note('second back', all); done();
    }
    @IsTest static void restricted() {
        CasParent__c p = parent('p'); CasA__c a = a('a', p); make('r', new CasR__c(Parent__c = p.Id, OnlyA__c = a.Id));
        drop('a', new List<SObject>{ a }); drop('p', new List<SObject>{ p }); note('deleted', 'CasA__c CasR__c'); back('p', new List<SObject>{ p }); note('undeleted', 'CasA__c CasR__c'); done();
    }
    @IsTest static void restrictedElsewhere() {
        CasParent__c p = parent('p'), q = parent('q'); CasA__c a = a('a', p); make('r', new CasR__c(Parent__c = q.Id, OnlyA__c = a.Id));
        drop('p', new List<SObject>{ p }); drop('p and q', new List<SObject>{ p, q }); note('deleted', 'CasA__c CasR__c'); done();
    }
    @IsTest static void childBefore() {
        CasParent__c p = parent('p'); CasA__c a = a('a', p); CasB__c b = b('b', p); a.ToB__c = b.Id; update a; b.ToA__c = a.Id; update b;
        delete a; delete p; note('deleted', 'CasA__c CasB__c'); undelete p; note('undeleted', 'CasA__c CasB__c'); done();
    }
    @IsTest static void triggers() {
        CasParent__c p = parent('p'); CasA__c a = a('a', p); CasB__c b = b('b', p); CasG__c g = g('g', a); make('o', new CasOut__c(ToA__c = a.Id)); a.ToB__c = b.Id; update a; b.ToA__c = a.Id; update b;
        CasLog.logging = true; delete p; CasLog.lines.add('undelete'); undelete p; CasLog.lines.add('delete child'); delete a; CasLog.lines.add('undelete child'); undelete a;
        for (Integer i = 0; i < CasLog.lines.size(); i++) { lines.add('step ' + i + ': ' + CasLog.lines[i]); } done();
    }
    @IsTest static void contacts() {
        Account x = new Account(Name = 'x'); insert x; Contact c1 = new Contact(LastName = 'c1', AccountId = x.Id), c2 = new Contact(LastName = 'c2', AccountId = x.Id); insert new List<Contact>{ c1, c2 };
        c1.ReportsToId = c2.Id; update c1; Contact c3 = new Contact(LastName = 'c3', AccountId = x.Id, ReportsToId = c1.Id); insert c3;
        delete x; people('deleted'); undelete x; people('undeleted'); done();
    }
    static void people(String label) {
        List<String> all = new List<String>(); for (Contact c : [SELECT LastName, IsDeleted, ReportsTo.LastName, ReportsToId, AccountId FROM Contact ORDER BY LastName ALL ROWS]) { all.add((c.IsDeleted ? 'x ' : '') + c.LastName + '(' + (c.ReportsToId == null ? '' : 'filled ' + c.ReportsTo.LastName) + (c.AccountId == null ? ' no account' : '') + ')'); }
        lines.add(label + ': ' + String.join(all, ', '));
    }
}

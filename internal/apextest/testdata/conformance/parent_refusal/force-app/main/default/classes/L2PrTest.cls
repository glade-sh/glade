@IsTest
private class L2PrTest {
    static List<String> out = new List<String>();
    @TestSetup static void access() {
        User me = new User(Id = UserInfo.getUserId());
        System.runAs(me) { insert new PermissionSetAssignment(AssigneeId = me.Id, PermissionSetId = [SELECT Id FROM PermissionSet WHERE Name = 'L2Pr'].Id); }
    }
    static Map<String, Id> ids = new Map<String, Id>();
    static void keep(List<SObject> l) { for (SObject r : l) ids.put((String) r.get('Name'), r.Id); }
    static Id mid(String name) { return ids.get(name.substring(0, 1).toUpperCase()); }
    static void bypass(Boolean yes) { L2PrSet__c s = L2PrSet__c.getOrgDefaults(); s.Off__c = yes; upsert s; }

    // Statements. Every list has rows of three parents: A, B (twice) and C.
    // B is the parent that is refused.
    static List<SObject> build(String op, Boolean two) {
        List<SObject> l = new List<SObject>();
        String plan = op == 'insert' || op == 'insertPart' ? 'a5=3 b5=7x b6=1 a6=2 c5=1' : op == 'update' ? 'a1=5 b1=9x b0=1 a0=3 c1=6' : op == 'upsert' ? 'a5=3 b1=9x b6=1 a1=5 c5=1' :
            op == 'delete' ? 'a1 b1 b0 a0 c1' : op == 'undelete' ? 'az bz by ay cz' : op == 'moveIn' ? 'a1>B c1=6 a0=3' : op == 'moveOut' ? 'b1>A c1=6 b0=1' : op == 'fine' ? 'b0=1 a1=5' : op == 'note' ? 'b1' : op == 'bad' ? 'a5=99 b5=7x a6=2' : '';
        for (String p : plan.split(' ')) {
            String name = p.substring(0, 2);
            SObject r = two ? (SObject) new L2PrRow__c() : (SObject) new L2PrLine__c();
            if (ids.containsKey(name)) r.Id = ids.get(name);
            else r.put('Mid__c', mid(name));
            if (op != 'delete' && op != 'undelete') {
                r.put('Name', name);
                if (p.contains('=')) r.put('Amount__c', Integer.valueOf(p.substring(3).remove('x')));
                if (p.contains('>')) r.put('Mid__c', mid(p.substring(3)));
                if (!two) r.put('Kind__c', p.contains('x') || op == 'note' ? 'x' : 'y');
            }
            l.add(r);
        }
        return l;
    }
    static void run(String op, List<SObject> l, Boolean all) {
        L2PrLog.events = new List<String>(); L2PrLog.off = false;
        List<String> s = new List<String>();
        try {
            if (op == 'delete') { for (Database.DeleteResult r : Database.delete(l, all)) s.add(errors(r.isSuccess(), r.getErrors()) + had(r.getId())); }
            else if (op == 'undelete') { for (Database.UndeleteResult r : Database.undelete(l, all)) s.add(errors(r.isSuccess(), r.getErrors()) + had(r.getId())); }
            else if (op == 'upsert') {
                List<Database.UpsertResult> rs = l[0] instanceof L2PrRow__c ? Database.upsert((List<L2PrRow__c>) l, all) : l[0] instanceof L2PrLine__c ? Database.upsert((List<L2PrLine__c>) l, all) : Database.upsert((List<Opportunity>) l, all);
                for (Database.UpsertResult r : rs) s.add(errors(r.isSuccess(), r.getErrors()) + had(r.getId()) + (r.isCreated() ? ' new' : ''));
            }
            else for (Database.SaveResult r : op.startsWith('insert') || op == 'bad' ? Database.insert(l, all) : Database.update(l, all)) s.add(errors(r.isSuccess(), r.getErrors()) + had(r.getId()));
        } catch (DmlException e) {
            s.add('THROWN ' + clean(e.getMessage()));
            for (Integer i = 0; i < e.getNumDml(); i++) s.add(e.getDmlIndex(i) + ' ' + e.getDmlType(i) + ' ' + clean(e.getDmlMessage(i)) + ' ' + e.getDmlFieldNames(i) + (e.getDmlId(i) == null ? '' : ' id'));
        } catch (Exception e) { s.add('THROWN ' + e.getTypeName() + ' ' + clean(e.getMessage())); }
        L2PrLog.off = true;
        String has = '';
        for (SObject r : l) has += r.Id == null ? '0' : '1';
        if (s.size() > 9) {
            List<String> brief = new List<String>(); Integer n = 0;
            for (Integer i = 0; i < s.size(); i++) { n++; if (i + 1 == s.size() || s[i + 1] != s[i]) { brief.add(n + 'x ' + s[i]); n = 0; } }
            s = brief;
            has = has.countMatches('0') + ' without id';
        }
        out.add((all ? 'all ' : 'part ') + op + '=' + String.join(L2PrLog.events, '; ') + ' = ' + String.join(s, '; ') + ' ids ' + has);
    }
    static String clean(String m) { return m.replaceAll('[a-zA-Z0-9]{15,18}', '<id>').replace('\n', ' ').left(400); }
    static String errors(Boolean ok, List<Database.Error> l) {
        String s = ok ? 'ok' : 'no';
        if (l != null) for (Database.Error e : l) s += ' ' + e.getStatusCode() + ' ' + clean(e.getMessage()) + ' ' + e.getFields();
        return s;
    }
    static String had(Id id) { return id == null ? '' : ' id'; }
    static void note(String s) { out[out.size() - 1] += s; }
    static void done() { System.assert(false, String.join(out, '\n')); }

    // T holds A and B, S holds C. A, B and C have the rows 2, 6, 4 and 5 each,
    // and 8 and 1 in the bin.
    static void lines(String mode, String top) {
        bypass(true);
        List<L2PrTop__c> t = new List<L2PrTop__c>{new L2PrTop__c(Name = 'T'), new L2PrTop__c(Name = 'S')}; insert t; keep(t);
        List<L2PrMid__c> m = new List<L2PrMid__c>();
        for (String n : new List<String>{'A', 'B', 'C'}) m.add(new L2PrMid__c(Name = n, Top__c = t[n == 'C' ? 1 : 0].Id));
        insert m; keep(m);
        List<L2PrLine__c> l = new List<L2PrLine__c>();
        for (String n : new List<String>{'a', 'b', 'c'}) {
            Integer i = 0;
            for (Integer v : new List<Integer>{2, 6, 4, 5}) l.add(new L2PrLine__c(Name = n + i++, Mid__c = mid(n), Amount__c = v, Kind__c = v == 6 ? 'x' : 'y'));
        }
        List<L2PrLine__c> bin = new List<L2PrLine__c>();
        for (String n : new List<String>{'a', 'b', 'c'}) { bin.add(new L2PrLine__c(Name = n + 'z', Mid__c = mid(n), Amount__c = 8, Kind__c = 'x')); bin.add(new L2PrLine__c(Name = n + 'y', Mid__c = mid(n), Amount__c = 1)); }
        l.addAll(bin); insert l; keep(l); delete bin;
        String field = mode == 'min' ? 'Min__c' : mode == 'max' ? 'Max__c' : mode == 'cnt' ? 'Cnt__c' : mode == 'fil' ? 'Fil__c' : 'Sum__c';
        m = Database.query('SELECT Id, Name, ' + field + ' FROM L2PrMid__c WHERE Top__c IN :t');
        for (L2PrMid__c x : m) { x.Mode__c = mode; x.Limit__c = x.Name == 'B' ? (Decimal) x.get(field) : 9999; x.Low__c = x.Name == 'B' ? x.Limit__c : -9999; }
        if (mode == 'alone') for (L2PrMid__c x : m) { x.Mode__c = 'sum'; if (x.Name == 'B') { x.Limit__c = 20; x.Low__c = 0; } }
        update m;
        for (L2PrTop__c x : t) { x.Mode__c = top; x.Limit__c = x.Name == 'T' ? 34 : 9999; x.Low__c = x.Name == 'T' ? 34 : -9999; }
        update t;
        bypass(mode == 'setOn');
    }
    static String stored() {
        String s = ' |';
        for (L2PrMid__c m : [SELECT Name, Sum__c, Min__c, Max__c, Cnt__c, Fil__c, Rsum__c, Limit__c FROM L2PrMid__c ORDER BY Name]) s += ' ' + m.Name + ' ' + m.Sum__c + '/' + m.Min__c + '/' + m.Max__c + '/' + m.Cnt__c + '/' + m.Fil__c + (m.Rsum__c == null || m.Rsum__c == 0 ? '' : ' rows ' + m.Rsum__c) + (m.Limit__c == 9999 ? '' : ' of ' + m.Limit__c);
        for (L2PrTop__c t : [SELECT Name, Total__c FROM L2PrTop__c ORDER BY Name]) s += ' ' + t.Name + ' ' + t.Total__c;
        s += ' :';
        for (L2PrLine__c l : [SELECT Name, Amount__c, Mid__r.Name FROM L2PrLine__c ORDER BY Name LIMIT 20]) s += ' ' + (l.Name.startsWithIgnoreCase(l.Mid__r.Name) ? '' : l.Mid__r.Name + '.') + l.Name + '=' + l.Amount__c;
        return s;
    }
    // What the next statements of the transaction find: the limits go, then B and A get one row each.
    static void following() {
        List<L2PrTop__c> t = [SELECT Id FROM L2PrTop__c]; for (L2PrTop__c x : t) { x.Mode__c = null; } update t;
        List<L2PrMid__c> m = [SELECT Id FROM L2PrMid__c]; for (L2PrMid__c x : m) { x.Mode__c = null; } update m;
        L2PrLog.events = new List<String>(); L2PrLog.off = false;
        insert new List<L2PrLine__c>{new L2PrLine__c(Name = 'b8', Mid__c = ids.get('B'), Amount__c = 1), new L2PrLine__c(Name = 'a8', Mid__c = ids.get('A'), Amount__c = 1)};
        L2PrLog.off = true;
        note(' then ' + String.join(L2PrLog.events, '; '));
    }
    static void line(String mode, String top, String ops) {
        System.runAs(new User(Id = UserInfo.getUserId())) {
            Savepoint start = Database.setSavepoint();
            for (String op : ops.split(' ')) for (Boolean all : new List<Boolean>{true, false}) {
                ids.clear();
                lines(mode, top);
                run(op, build(op, false), all);
                note(stored());
                following();
                Database.rollback(start);
            }
        }
        done();
    }
    // Rows with two masters: A, B and C as before, and O, P. B and P are refused.
    static void pair(String mode, String other, String op) {
        System.runAs(new User(Id = UserInfo.getUserId())) {
            Savepoint start = Database.setSavepoint();
            for (Boolean all : new List<Boolean>{true, false}) {
                ids.clear(); bypass(true);
                L2PrTop__c t = new L2PrTop__c(Name = 'T'); insert t;
                List<L2PrMid__c> m = new List<L2PrMid__c>();
                for (String n : new List<String>{'A', 'B', 'C'}) m.add(new L2PrMid__c(Name = n, Top__c = t.Id, Mode__c = mode, Limit__c = 9999, Low__c = -9999));
                insert m; keep(m);
                List<L2PrOther__c> o = new List<L2PrOther__c>();
                for (String n : new List<String>{'O', 'P'}) o.add(new L2PrOther__c(Name = n, Mode__c = other, Limit__c = 9999, Low__c = -9999));
                insert o; keep(o);
                List<L2PrRow__c> l = new List<L2PrRow__c>();
                // ao, bo, ap, bp and co, the masters in the name.
                for (String n : new List<String>{'ao', 'bo', 'ap', 'bp', 'co'}) l.add(new L2PrRow__c(Name = n, Mid__c = mid(n), Other__c = ids.get(n.substring(1).toUpperCase()), Amount__c = 2));
                if (op == 'undelete') { insert l; delete l; }
                if (op != 'insert' && op != 'undelete') insert l;
                for (L2PrMid__c x : [SELECT Name, Rsum__c FROM L2PrMid__c WHERE Name = 'B']) { x.Limit__c = x.Low__c = x.Rsum__c == null ? 0 : x.Rsum__c; update x; }
                for (L2PrOther__c x : [SELECT Name, Rsum__c FROM L2PrOther__c WHERE Name = 'P']) { x.Limit__c = x.Low__c = x.Rsum__c == null ? 0 : x.Rsum__c; update x; }
                if (op == 'update') for (L2PrRow__c r : l) r.Amount__c = 3;
                if (op == 'upsert') {
                    for (Integer i = 0; i < l.size(); i++) { if (Math.mod(i, 2) == 0) l[i] = new L2PrRow__c(Name = l[i].Name + 'n', Mid__c = l[i].Mid__c, Other__c = l[i].Other__c, Amount__c = 1); else l[i].Amount__c = 3; }
                }
                run(op, l, all);
                note(' |');
                for (L2PrMid__c x : [SELECT Name, Rsum__c FROM L2PrMid__c ORDER BY Name]) note(' ' + x.Name + ' ' + x.Rsum__c);
                for (L2PrOther__c x : [SELECT Name, Rsum__c FROM L2PrOther__c ORDER BY Name]) note(' ' + x.Name + ' ' + x.Rsum__c);
                note(' :');
                for (L2PrRow__c r : [SELECT Name, Amount__c FROM L2PrRow__c ORDER BY Name]) note(' ' + r.Name + '=' + r.Amount__c);
                Database.rollback(start);
            }
        }
        done();
    }
    // Statements on the parents themselves: B leaves T or comes back, and the
    // second master of a row goes with the row.
    static void whole(String op, String mode, String top) {
        System.runAs(new User(Id = UserInfo.getUserId())) {
            Savepoint start = Database.setSavepoint();
            for (Boolean all : new List<Boolean>{true, false}) {
                ids.clear();
                lines('none', 'none');
                if (op == 'undelete') delete [SELECT Id FROM L2PrMid__c WHERE Name = 'B'];
                L2PrTop__c t = [SELECT Total__c FROM L2PrTop__c WHERE Name = 'T'];
                t.Mode__c = top; t.Limit__c = t.Low__c = t.Total__c; update t;
                run(op, new List<SObject>{new L2PrMid__c(Id = ids.get('B')), new L2PrMid__c(Id = ids.get('C'))}, all);
                note(stored());
                Database.rollback(start);
            }
        }
        done();
    }
    static void second(String mode) {
        System.runAs(new User(Id = UserInfo.getUserId())) {
            Savepoint start = Database.setSavepoint();
            for (Boolean all : new List<Boolean>{true, false}) {
                ids.clear(); lines('none', 'none');
                L2PrOther__c o = new L2PrOther__c(Name = 'O'), p = new L2PrOther__c(Name = 'P'); insert o; insert p;
                L2PrMid__c b = [SELECT Id FROM L2PrMid__c WHERE Name = 'B'];
                insert new List<L2PrRow__c>{new L2PrRow__c(Name = 'bo', Mid__c = ids.get('B'), Other__c = o.Id, Amount__c = 1), new L2PrRow__c(Name = 'ap', Mid__c = ids.get('A'), Other__c = p.Id, Amount__c = 1)};
                b.Mode__c = mode; b.Limit__c = b.Low__c = 1; update b;
                run('delete', new List<SObject>{new L2PrOther__c(Id = o.Id), new L2PrOther__c(Id = p.Id)}, all);
                note(stored() + ' others ' + [SELECT COUNT() FROM L2PrOther__c] + ' rows ' + [SELECT COUNT() FROM L2PrRow__c]);
                Database.rollback(start);
            }
        }
        done();
    }
    // 201 rows in one list: chunks of 200 and 1.
    static void many(String mode, Integer lim, String first, String last) {
        System.runAs(new User(Id = UserInfo.getUserId())) {
            Savepoint start = Database.setSavepoint();
            for (Boolean all : new List<Boolean>{true, false}) {
                ids.clear(); lines(mode, 'none');
                L2PrMid__c b = [SELECT Id, Limit__c FROM L2PrMid__c WHERE Name = 'B'];
                if (lim != null) { b.Limit__c = lim; b.Low__c = 0; update b; }
                List<SObject> l = new List<SObject>();
                for (Integer i = 0; i < 201; i++) l.add(new L2PrLine__c(Name = 'z' + i, Mid__c = mid(i < 200 ? first : last), Amount__c = 1));
                run('insert', l, all);
                String s = ' |';
                for (L2PrMid__c m : [SELECT Name, Sum__c, Cnt__c FROM L2PrMid__c ORDER BY Name]) s += ' ' + m.Name + ' ' + m.Sum__c + '/' + m.Cnt__c;
                note(s);
                Database.rollback(start);
            }
        }
        done();
    }
    // A parent whose rule is violated already, and rows that may leave its one roll-up alone.
    static void lone(String kind) {
        System.runAs(new User(Id = UserInfo.getUserId())) {
            for (String how : new List<String>{'same', 'zero', 'blank', 'low', 'plain'}) {
                bypass(true);
                SObject u = Schema.getGlobalDescribe().get(kind + '__c').newSObject(); u.put('Name', how); u.put('Mode__c', 'old'); insert u;
                SObject r = Schema.getGlobalDescribe().get(kind + 'Row__c').newSObject(); r.put('Lone__c', u.Id); r.put('Name', 'a'); r.put('Amount__c', 5); r.put('Kind__c', 'x'); insert r;
                bypass(false);
                SObject n = Schema.getGlobalDescribe().get(kind + 'Row__c').newSObject(); n.put('Lone__c', u.Id); n.put('Name', how); n.put('Kind__c', how == 'plain' ? 'y' : 'x');
                n.put('Amount__c', how == 'same' ? 5 : how == 'zero' ? 0 : how == 'blank' ? null : how == 'low' ? 1 : 9);
                run('insert', new List<SObject>{n}, false);
                out[out.size() - 1] = how + ' ' + out[out.size() - 1].removeStart('part ');
                run('update', new List<SObject>{r.getSObjectType().newSObject(r.Id)}, false);
                out[out.size() - 1] = how + ' ' + out[out.size() - 1].removeStart('part ');
            }
        }
        done();
    }
    // Account and its opportunities.
    static Opportunity deal(String name, Integer amount) { return new Opportunity(Name = name, AccountId = mid(name), StageName = 'Prospecting', CloseDate = Date.newInstance(2030, 1, 1), Amount = amount); }
    static void account(String mode, String op) {
        System.runAs(new User(Id = UserInfo.getUserId())) {
            Savepoint start = Database.setSavepoint();
            for (Boolean all : new List<Boolean>{true, false}) {
                ids.clear();
                List<Account> a = new List<Account>{new Account(Name = 'A'), new Account(Name = 'B')}; insert a; keep(a);
                List<Opportunity> l = new List<Opportunity>{deal('a0', 5), deal('b0', 5), deal('b1', 1)}; insert l;
                if (op == 'undelete') delete l;
                for (Account x : a) { x.L2PrMode__c = mode; x.L2PrLimit__c = x.Name == 'B' ? (op == 'delete' ? 3 : op == 'undelete' ? 0 : 6) : 9999; }
                if (op == 'delete') { l[2].Amount = -9; update l; a[1].L2PrLimit__c = 0; }
                update a;
                if (op == 'insert') l = new List<Opportunity>{deal('a2', 1), deal('b2', 1), deal('b3', 0)};
                if (op == 'update') for (Opportunity o : l) o.Amount = 7;
                if (op == 'upsert') { l[0].Amount = 7; l[1].Amount = 7; l[2] = deal('b4', 1); }
                run(op, l, all);
                note(' |');
                for (Account x : [SELECT Name, L2PrSum__c FROM Account WHERE Id IN :a ORDER BY Name]) note(' ' + x.Name + ' ' + x.L2PrSum__c);
                note(' :');
                for (Opportunity o : [SELECT Name, Amount FROM Opportunity WHERE AccountId IN :a ORDER BY Name]) note(' ' + o.Name + '=' + o.Amount);
                Database.rollback(start);
            }
        }
        done();
    }
    static void items(String op) {
        System.runAs(new User(Id = UserInfo.getUserId())) {
            Savepoint start = Database.setSavepoint();
            for (Boolean all : new List<Boolean>{true, false}) {
                ids.clear();
                Id book = Test.getStandardPricebookId();
                Product2 p = new Product2(Name = 'p', IsActive = true); insert p;
                PricebookEntry e = new PricebookEntry(Pricebook2Id = book, Product2Id = p.Id, UnitPrice = 1, IsActive = true); insert e;
                Account a = new Account(Name = 'A'); insert a;
                List<Opportunity> o = new List<Opportunity>();
                for (String n : new List<String>{'a', 'b'}) o.add(new Opportunity(Name = n, AccountId = a.Id, StageName = 'Prospecting', CloseDate = Date.newInstance(2030, 1, 1), Pricebook2Id = book, L2PrLimit__c = n == 'a' ? 9999 : 2));
                insert o;
                List<OpportunityLineItem> l = new List<OpportunityLineItem>{new OpportunityLineItem(OpportunityId = o[0].Id, PricebookEntryId = e.Id, Quantity = 1, UnitPrice = 1), new OpportunityLineItem(OpportunityId = o[1].Id, PricebookEntryId = e.Id, Quantity = 1, UnitPrice = 1)};
                insert l;
                if (op == 'insert') l = new List<OpportunityLineItem>{new OpportunityLineItem(OpportunityId = o[0].Id, PricebookEntryId = e.Id, Quantity = 3, UnitPrice = 1), new OpportunityLineItem(OpportunityId = o[1].Id, PricebookEntryId = e.Id, Quantity = 3, UnitPrice = 1)};
                if (op == 'update') { l[0].Quantity = 3; l[1].Quantity = 3; }
                run(op, l, all);
                note(' |');
                for (Opportunity x : [SELECT Name, L2PrQty__c, Amount FROM Opportunity WHERE Id IN :o ORDER BY Name]) note(' ' + x.Name + ' ' + x.L2PrQty__c + ' amount ' + x.Amount);
                Database.rollback(start);
            }
        }
        done();
    }
    // Statements of one record that is no list.
    static void single(String mode) {
        System.runAs(new User(Id = UserInfo.getUserId())) {
            Savepoint start = Database.setSavepoint();
            for (String op : new List<String>{'insert', 'update', 'upsertNew', 'upsertOld', 'delete', 'undelete'}) for (Boolean all : new List<Boolean>{true, false}) {
                ids.clear(); lines(mode, 'none');
                L2PrLine__c r = op == 'insert' || op == 'upsertNew' ? new L2PrLine__c(Name = 'b5', Mid__c = ids.get('B'), Amount__c = 7) : op == 'undelete' ? new L2PrLine__c(Id = ids.get('bz')) : op == 'delete' ? new L2PrLine__c(Id = ids.get('b1')) : new L2PrLine__c(Id = ids.get('b1'), Amount__c = 9);
                L2PrLog.events = new List<String>(); L2PrLog.off = false;
                String s;
                try {
                    if (op == 'insert' || op == 'update') { Database.SaveResult x = op == 'insert' ? Database.insert(r, all) : Database.update(r, all); s = errors(x.isSuccess(), x.getErrors()) + had(x.getId()); }
                    if (op.startsWith('upsert')) { Database.UpsertResult x = Database.upsert(r, all); s = errors(x.isSuccess(), x.getErrors()) + had(x.getId()) + (x.isCreated() ? ' new' : ''); }
                    if (op == 'delete') { Database.DeleteResult x = Database.delete(r, all); s = errors(x.isSuccess(), x.getErrors()) + had(x.getId()); }
                    if (op == 'undelete') { Database.UndeleteResult x = Database.undelete(r, all); s = errors(x.isSuccess(), x.getErrors()) + had(x.getId()); }
                } catch (DmlException e) { s = 'THROWN ' + clean(e.getMessage()) + ' ' + e.getNumDml() + ' ' + e.getDmlType(0) + ' ' + e.getDmlFieldNames(0); }
                L2PrLog.off = true;
                out.add((all ? 'all ' : 'part ') + op + '=' + String.join(L2PrLog.events, '; ') + ' = ' + s + ' ids ' + (r.Id == null ? '0' : '1') + stored());
                Database.rollback(start);
            }
        }
        done();
    }
    @IsTest static void sumInsert() { line('sum', 'none', 'insert'); }
    @IsTest static void sumUpdate() { line('sum', 'none', 'update'); }
    @IsTest static void sumUpsert() { line('sum', 'none', 'upsert'); }
    @IsTest static void sumDelete() { line('sum', 'none', 'delete'); }
    @IsTest static void sumUndelete() { line('sum', 'none', 'undelete'); }
    @IsTest static void minInsert() { line('min', 'none', 'insert'); }
    @IsTest static void minUpdate() { line('min', 'none', 'update'); }
    @IsTest static void minUpsert() { line('min', 'none', 'upsert'); }
    @IsTest static void minDelete() { line('min', 'none', 'delete'); }
    @IsTest static void minUndelete() { line('min', 'none', 'undelete'); }
    @IsTest static void maxInsert() { line('max', 'none', 'insert'); }
    @IsTest static void maxUpdate() { line('max', 'none', 'update'); }
    @IsTest static void maxUpsert() { line('max', 'none', 'upsert'); }
    @IsTest static void maxDelete() { line('max', 'none', 'delete'); }
    @IsTest static void maxUndelete() { line('max', 'none', 'undelete'); }
    @IsTest static void cntInsert() { line('cnt', 'none', 'insert'); }
    @IsTest static void cntUpdate() { line('cnt', 'none', 'update'); }
    @IsTest static void cntUpsert() { line('cnt', 'none', 'upsert'); }
    @IsTest static void cntDelete() { line('cnt', 'none', 'delete'); }
    @IsTest static void cntUndelete() { line('cnt', 'none', 'undelete'); }
    @IsTest static void filInsert() { line('fil', 'none', 'insert'); }
    @IsTest static void filUpdate() { line('fil', 'none', 'update'); }
    @IsTest static void filUpsert() { line('fil', 'none', 'upsert'); }
    @IsTest static void filDelete() { line('fil', 'none', 'delete'); }
    @IsTest static void filUndelete() { line('fil', 'none', 'undelete'); }
    @IsTest static void leftInsert() { line('left', 'none', 'insert'); }
    @IsTest static void leftUpdate() { line('left', 'none', 'update'); }
    @IsTest static void leftUpsert() { line('left', 'none', 'upsert'); }
    @IsTest static void leftDelete() { line('left', 'none', 'delete'); }
    @IsTest static void leftUndelete() { line('left', 'none', 'undelete'); }
    @IsTest static void oldInsert() { line('old', 'none', 'insert'); }
    @IsTest static void oldUpdate() { line('old', 'none', 'update'); }
    @IsTest static void oldUpsert() { line('old', 'none', 'upsert'); }
    @IsTest static void oldDelete() { line('old', 'none', 'delete'); }
    @IsTest static void oldUndelete() { line('old', 'none', 'undelete'); }
    @IsTest static void beforeInsert() { line('before', 'none', 'insert'); }
    @IsTest static void beforeUpdate() { line('before', 'none', 'update'); }
    @IsTest static void beforeUpsert() { line('before', 'none', 'upsert'); }
    @IsTest static void beforeDelete() { line('before', 'none', 'delete'); }
    @IsTest static void beforeUndelete() { line('before', 'none', 'undelete'); }
    @IsTest static void afterInsert() { line('after', 'none', 'insert'); }
    @IsTest static void afterUpdate() { line('after', 'none', 'update'); }
    @IsTest static void afterUpsert() { line('after', 'none', 'upsert'); }
    @IsTest static void afterDelete() { line('after', 'none', 'delete'); }
    @IsTest static void afterUndelete() { line('after', 'none', 'undelete'); }
    @IsTest static void throwInsert() { line('throw', 'none', 'insert'); }
    @IsTest static void throwUpdate() { line('throw', 'none', 'update'); }
    @IsTest static void throwUpsert() { line('throw', 'none', 'upsert'); }
    @IsTest static void throwDelete() { line('throw', 'none', 'delete'); }
    @IsTest static void throwUndelete() { line('throw', 'none', 'undelete'); }
    @IsTest static void flowbInsert() { line('flowb', 'none', 'insert'); }
    @IsTest static void flowbUpdate() { line('flowb', 'none', 'update'); }
    @IsTest static void flowbUpsert() { line('flowb', 'none', 'upsert'); }
    @IsTest static void flowbDelete() { line('flowb', 'none', 'delete'); }
    @IsTest static void flowbUndelete() { line('flowb', 'none', 'undelete'); }
    @IsTest static void flowaInsert() { line('flowa', 'none', 'insert'); }
    @IsTest static void flowaUpdate() { line('flowa', 'none', 'update'); }
    @IsTest static void flowaUpsert() { line('flowa', 'none', 'upsert'); }
    @IsTest static void flowaDelete() { line('flowa', 'none', 'delete'); }
    @IsTest static void flowaUndelete() { line('flowa', 'none', 'undelete'); }
    @IsTest static void sumMove() { line('sum', 'none', 'moveIn moveOut'); }
    @IsTest static void beforeMove() { line('before', 'none', 'moveIn moveOut'); }
    @IsTest static void afterMove() { line('after', 'none', 'moveIn moveOut'); }
    @IsTest static void fieldInsert() { line('field', 'none', 'insert'); }
    @IsTest static void fieldUpdate() { line('field', 'none', 'update'); }
    @IsTest static void permInsert() { line('perm', 'none', 'insert'); }
    @IsTest static void permUpdate() { line('perm', 'none', 'update'); }
    @IsTest static void setInsert() { line('set', 'none', 'insert'); }
    @IsTest static void setUpdate() { line('set', 'none', 'update'); }
    @IsTest static void setOnInsert() { line('setOn', 'none', 'insert'); }
    @IsTest static void setOnUpdate() { line('setOn', 'none', 'update'); }
    @IsTest static void twoInsert() { line('two', 'none', 'insert'); }
    @IsTest static void twoUpdate() { line('two', 'none', 'update'); }
    @IsTest static void newInsert() { line('new', 'none', 'insert'); }
    @IsTest static void newUpdate() { line('new', 'none', 'update'); }
    @IsTest static void chgInsert() { line('chg', 'none', 'insert'); }
    @IsTest static void chgUpdate() { line('chg', 'none', 'update'); }
    @IsTest static void beforeFieldInsert() { line('beforeField', 'none', 'insert'); }
    @IsTest static void beforeFieldUpdate() { line('beforeField', 'none', 'update'); }
    @IsTest static void afterFieldInsert() { line('afterField', 'none', 'insert'); }
    @IsTest static void afterFieldUpdate() { line('afterField', 'none', 'update'); }
    @IsTest static void fixInsert() { line('fix', 'none', 'insert'); }
    @IsTest static void fixUpdate() { line('fix', 'none', 'update'); }
    @IsTest static void breakInsert() { line('break', 'none', 'insert'); }
    @IsTest static void breakUpdate() { line('break', 'none', 'update'); }
    @IsTest static void aloneInsert() { line('alone', 'none', 'insert'); }
    @IsTest static void aloneUpdate() { line('alone', 'none', 'update'); }
    @IsTest static void noneInsert() { line('none', 'none', 'insert'); }
    @IsTest static void noneUpdate() { line('none', 'none', 'update'); }
    @IsTest static void permOnInsert() { System.runAs(new User(Id = UserInfo.getUserId())) { insert new PermissionSetAssignment(AssigneeId = UserInfo.getUserId(), PermissionSetId = [SELECT Id FROM PermissionSet WHERE Name = 'L2PrBypass'].Id); } line('permOn', 'none', 'insert'); }
    @IsTest static void permOnUpdate() { System.runAs(new User(Id = UserInfo.getUserId())) { insert new PermissionSetAssignment(AssigneeId = UserInfo.getUserId(), PermissionSetId = [SELECT Id FROM PermissionSet WHERE Name = 'L2PrBypass'].Id); } line('permOn', 'none', 'update'); }
    @IsTest static void sumBad() { line('sum', 'none', 'bad note'); }
    @IsTest static void afterBad() { line('after', 'none', 'bad note'); }
    @IsTest static void oldBad() { line('old', 'none', 'bad note'); }
    @IsTest static void topRuleInsert() { line('none', 'rule', 'insert'); }
    @IsTest static void topRuleUpdate() { line('none', 'rule', 'update'); }
    @IsTest static void topRuleUpsert() { line('none', 'rule', 'upsert'); }
    @IsTest static void topRuleDelete() { line('none', 'rule', 'delete'); }
    @IsTest static void topRuleUndelete() { line('none', 'rule', 'undelete'); }
    @IsTest static void topBeforeInsert() { line('none', 'before', 'insert'); }
    @IsTest static void topBeforeUpdate() { line('none', 'before', 'update'); }
    @IsTest static void topBeforeUpsert() { line('none', 'before', 'upsert'); }
    @IsTest static void topBeforeDelete() { line('none', 'before', 'delete'); }
    @IsTest static void topBeforeUndelete() { line('none', 'before', 'undelete'); }
    @IsTest static void topAfterInsert() { line('none', 'after', 'insert'); }
    @IsTest static void topAfterUpdate() { line('none', 'after', 'update'); }
    @IsTest static void topAfterUpsert() { line('none', 'after', 'upsert'); }
    @IsTest static void topAfterDelete() { line('none', 'after', 'delete'); }
    @IsTest static void topAfterUndelete() { line('none', 'after', 'undelete'); }
    @IsTest static void bothInsert() { line('sum', 'rule', 'insert'); }
    @IsTest static void bothAfterInsert() { line('after', 'after', 'insert'); }
    @IsTest static void pairRowRuleInsert() { pair('row', 'rule', 'insert'); }
    @IsTest static void pairRowRuleUpdate() { pair('row', 'rule', 'update'); }
    @IsTest static void pairRowRuleUpsert() { pair('row', 'rule', 'upsert'); }
    @IsTest static void pairRowRuleDelete() { pair('row', 'rule', 'delete'); }
    @IsTest static void pairRowRuleUndelete() { pair('row', 'rule', 'undelete'); }
    @IsTest static void pairAfterRuleInsert() { pair('after', 'rule', 'insert'); }
    @IsTest static void pairAfterRuleUpdate() { pair('after', 'rule', 'update'); }
    @IsTest static void pairAfterRuleUpsert() { pair('after', 'rule', 'upsert'); }
    @IsTest static void pairAfterRuleDelete() { pair('after', 'rule', 'delete'); }
    @IsTest static void pairAfterRuleUndelete() { pair('after', 'rule', 'undelete'); }
    @IsTest static void pairRowAfterInsert() { pair('row', 'after', 'insert'); }
    @IsTest static void pairRowAfterUpdate() { pair('row', 'after', 'update'); }
    @IsTest static void pairRowAfterUpsert() { pair('row', 'after', 'upsert'); }
    @IsTest static void pairRowAfterDelete() { pair('row', 'after', 'delete'); }
    @IsTest static void pairRowAfterUndelete() { pair('row', 'after', 'undelete'); }
    @IsTest static void pairAfterAfterInsert() { pair('after', 'after', 'insert'); }
    @IsTest static void pairAfterAfterUpdate() { pair('after', 'after', 'update'); }
    @IsTest static void pairAfterAfterUpsert() { pair('after', 'after', 'upsert'); }
    @IsTest static void pairAfterAfterDelete() { pair('after', 'after', 'delete'); }
    @IsTest static void pairAfterAfterUndelete() { pair('after', 'after', 'undelete'); }
    @IsTest static void pairBeforeRuleInsert() { pair('before', 'rule', 'insert'); }
    @IsTest static void pairBeforeRuleUpdate() { pair('before', 'rule', 'update'); }
    @IsTest static void pairBeforeRuleUpsert() { pair('before', 'rule', 'upsert'); }
    @IsTest static void pairBeforeRuleDelete() { pair('before', 'rule', 'delete'); }
    @IsTest static void pairBeforeRuleUndelete() { pair('before', 'rule', 'undelete'); }
    @IsTest static void pairRowBeforeInsert() { pair('row', 'before', 'insert'); }
    @IsTest static void pairRowBeforeUpdate() { pair('row', 'before', 'update'); }
    @IsTest static void pairRowBeforeUpsert() { pair('row', 'before', 'upsert'); }
    @IsTest static void pairRowBeforeDelete() { pair('row', 'before', 'delete'); }
    @IsTest static void pairRowBeforeUndelete() { pair('row', 'before', 'undelete'); }
    @IsTest static void wholeRuleDelete() { whole('delete', 'none', 'rule'); }
    @IsTest static void wholeRuleUndelete() { whole('undelete', 'none', 'rule'); }
    @IsTest static void wholeBeforeDelete() { whole('delete', 'none', 'before'); }
    @IsTest static void wholeBeforeUndelete() { whole('undelete', 'none', 'before'); }
    @IsTest static void wholeAfterDelete() { whole('delete', 'none', 'after'); }
    @IsTest static void wholeAfterUndelete() { whole('undelete', 'none', 'after'); }
    @IsTest static void otherRow() { second('row'); }
    @IsTest static void otherAfter() { second('after'); }
    @IsTest static void otherBefore() { second('before'); }
    @IsTest static void singleSum() { single('sum'); }
    @IsTest static void singleBefore() { single('before'); }
    @IsTest static void singleAfter() { single('after'); }
    @IsTest static void singleThrow() { single('throw'); }
    @IsTest static void singleFlowa() { single('flowa'); }
    @IsTest static void duoA() { line('duoA', 'none', 'insert'); }
    @IsTest static void duoB() { line('duoB', 'none', 'insert'); }
    @IsTest static void manySum() { many('sum', 217, 'b', 'b'); }
    @IsTest static void manySumFirst() { many('sum', 30, 'b', 'a'); }
    @IsTest static void manySumBoth() { many('sum', 30, 'b', 'b'); }
    @IsTest static void manyAfterLast() { many('after', null, 'a', 'b'); }
    @IsTest static void manyAfterFirst() { many('after', null, 'b', 'a'); }
    @IsTest static void loneMin() { lone('L2PrLone'); }
    @IsTest static void loneFil() { lone('L2PrSolo'); }
    @IsTest static void accountRuleInsert() { account('rule', 'insert'); }
    @IsTest static void accountRuleUpdate() { account('rule', 'update'); }
    @IsTest static void accountRuleUpsert() { account('rule', 'upsert'); }
    @IsTest static void accountRuleDelete() { account('rule', 'delete'); }
    @IsTest static void accountRuleUndelete() { account('rule', 'undelete'); }
    @IsTest static void accountBeforeInsert() { account('before', 'insert'); }
    @IsTest static void accountBeforeUpdate() { account('before', 'update'); }
    @IsTest static void accountBeforeUpsert() { account('before', 'upsert'); }
    @IsTest static void accountBeforeDelete() { account('before', 'delete'); }
    @IsTest static void accountBeforeUndelete() { account('before', 'undelete'); }
    @IsTest static void accountAfterInsert() { account('after', 'insert'); }
    @IsTest static void accountAfterUpdate() { account('after', 'update'); }
    @IsTest static void accountAfterUpsert() { account('after', 'upsert'); }
    @IsTest static void accountAfterDelete() { account('after', 'delete'); }
    @IsTest static void accountAfterUndelete() { account('after', 'undelete'); }
    @IsTest static void itemsInsert() { items('insert'); }
    @IsTest static void itemsUpdate() { items('update'); }
    @IsTest static void itemsDelete() { items('delete'); }
}

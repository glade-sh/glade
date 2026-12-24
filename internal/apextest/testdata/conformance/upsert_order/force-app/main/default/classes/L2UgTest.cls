@IsTest
public class L2UgTest {
    static List<String> out = new List<String>();
    static System.Savepoint sp;
    static Map<String, L2Parent__c> parents = new Map<String, L2Parent__c>();
    static Integer key = 0;
    static Boolean named = false;
    public static String clean(String m) { return m.replaceAll('\\b(?=\\w*\\d)[a-zA-Z0-9]{15}([A-Z0-5]{3})?\\b', '<id>'); }
    // One letter per row: n new, s stored. A colon gives its mode, @ its parent.
    static List<L2Row__c> rows(String shape) {
        List<L2Row__c> l = new List<L2Row__c>(), stored = new List<L2Row__c>();
        List<String> modes = new List<String>();
        for (String part : shape.split(' ')) {
            List<String> at = part.split('@'), p = at[0].split(':');
            L2Row__c r = new L2Row__c(Name = p[0] + l.size(), Ext__c = 'k' + (key++), Parent__c = parents.get(at.size() > 1 ? at[1] : 'p').Id, Amount__c = 1);
            r.ExtN__c = r.Ext__c; modes.add(p.size() > 1 ? p[1] : null);
            l.add(r); if (p[0] == 's') stored.add(r);
        }
        L2UfLog.off = true; insert stored; L2UfLog.off = false;
        for (Integer i = 0; i < l.size(); i++) { if (modes[i] != null) l[i].Mode__c = modes[i]; if (l[i].Id != null) l[i].Amount__c = 10; }
        return l;
    }
    static List<L2Row__c> many(Integer size, Map<Integer, String> modes) {
        List<String> s = new List<String>();
        for (Integer i = 0; i < size; i++) s.add((Math.mod(i, 2) == 0 ? 's' : 'n') + (modes.containsKey(i) ? ':' + modes.get(i) : ''));
        return rows(String.join(s, ' '));
    }
    static String error(Integer i, String id, String code, String message, List<String> fields) { return i + ':' + id + code + ' ' + clean(message) + (named ? ' ' + fields : ''); }
    static List<String> trim(List<String> s) { return s.size() < 8 ? s : new List<String>{s[0], s[1], s[2], '.. ' + s.size() + ' ..', s[s.size() - 1]}; }
    static void go(String n, List<L2Row__c> l, String how) {
        if ((how == 'save' || how == 'update') && l[0].Id != null) { List<L2Row__c> slim = new List<L2Row__c>(); for (L2Row__c r : l) slim.add(r.isSet('Parent__c') ? new L2Row__c(Id = r.Id, Name = r.Name, Mode__c = r.Mode__c, Amount__c = r.Amount__c) : r); l = slim; }
        List<String> s = new List<String>(), each = new List<String>(); Integer i = 0, good = 0, st = Limits.getDmlStatements(), dr = Limits.getDmlRows();
        try {
            if (how == 'insert') insert l;
            else if (how == 'update') update l;
            else if (how == 'statement') upsert l;
            else if (how == 'statement ext') upsert l Ext__c;
            else if (how == 'statement extn') upsert l ExtN__c;
            else if (how == 'save') { for (Database.SaveResult r : l[0].Id == null ? Database.insert(l, false) : Database.update(l, false)) { if (r.isSuccess()) each.add(i + ':ok'); else each.add(error(i, r.getId() == null ? '' : 'id ', '' + r.getErrors()[0].getStatusCode(), r.getErrors()[0].getMessage(), r.getErrors()[0].getFields())); i++; } }
            else for (Database.UpsertResult r : how.endsWith('extn') ? Database.upsert(l, L2Row__c.ExtN__c, how.startsWith('all')) : how.endsWith('ext') ? Database.upsert(l, L2Row__c.Ext__c, how.startsWith('all')) : Database.upsert(l, how == 'all')) {
                if (r.isSuccess()) good++;
                if (l.size() < 10 && r.isSuccess()) each.add(i + ':ok' + (r.isCreated() ? ' new' : ''));
                if (!r.isSuccess()) each.add(error(i, r.getId() == null ? '' : 'id ', '' + r.getErrors()[0].getStatusCode(), r.getErrors()[0].getMessage(), r.getErrors()[0].getFields()));
                i++;
            }
        } catch (DmlException e) {
            s.add(clean(e.getMessage()).left(160));
            for (Integer x = 0; x < e.getNumDml(); x++) each.add(error(e.getDmlIndex(x), e.getDmlId(x) == null ? '' : 'id ', e.getDmlStatusCode(x), e.getDmlMessage(x), e.getDmlFieldNames(x)));
            s.add('errors ' + e.getNumDml());
        } catch (Exception e) { s.add(clean(e.getTypeName() + ' ' + e.getMessage())); }
        s.addAll(trim(each));
        String ids = '';
        for (L2Row__c r : l) ids += r.Id == null ? '-' : 'i';
        s.add('limits ' + (Limits.getDmlStatements() - st) + '/' + (Limits.getDmlRows() - dr) + (l.size() < 10 ? ' ids ' + ids : ''));
        List<L2Row__c> now = [SELECT Name, Amount__c, Seen__c FROM L2Row__c ORDER BY Name, Amount__c];
        if (l.size() < 10) for (L2Row__c r : now) s.add(r.Name + '=' + r.Amount__c); else s.add('good ' + good + ' stored ' + now.size());
        String totals = '';
        for (L2Parent__c p : [SELECT Name, Total__c FROM L2Parent__c ORDER BY Name]) if (p.Total__c != 0) totals += p.Name + '=' + p.Total__c + ' ';
        s.add('totals ' + totals + 'marks ' + [SELECT COUNT() FROM L2Mark__c]);
        s.add('events ' + String.join(L2UfLog.events, ', ')); L2UfLog.events.clear(); L2UfLog.runs = 0;
        out.add(n + ' ' + how + '=' + String.join(s, ' | '));
    }
    static void one(String n, List<L2Row__c> l, String how) { go(n, l, how); Database.rollback(sp); }
    static void ready() {
        User me = new User(Id = UserInfo.getUserId());
        System.runAs(me) { insert new PermissionSetAssignment(AssigneeId = me.Id, PermissionSetId = [SELECT Id FROM PermissionSet WHERE Name = 'L2Ups'].Id); }
        L2UfLog.off = true;
        for (String n : new List<String>{'p', 'pb', 'pc', 'pa', 'pe', 'px'}) parents.put(n, new L2Parent__c(Name = n));
        insert parents.values(); L2UfLog.off = false;
        sp = Database.setSavepoint();
    }
    static void done() { System.assert(false, String.join(out, '\n')); }
    static void each(List<String> shapes, List<String> hows) {
        ready();
        System.runAs(new User(Id = UserInfo.getUserId())) { for (String shape : shapes) for (String how : hows) one(shape, rows(shape), how); }
        done();
    }
    // An exception of an assertion, a flow or a roll-up trigger, alone and with a refusal in the other group.
    static void thrown(String mode, String how) {
        String x = mode.startsWith('p') ? '@' + mode : ':' + mode;
        each(new List<String>{'s' + x + ' n', 'n' + x + ' s', 'n:nob s' + x, 's:nob n' + x, 's' + x + ' n:nob', 'n' + x + ' s:nob'}, new List<String>{how});
    }
    static void thrownTwo(String mode, String how) {
        String x = mode.startsWith('p') ? '@' + mode : ':' + mode;
        each(new List<String>{'n:noa s' + x, 's:noa n' + x, 'n' + x + ' n s'}, new List<String>{how});
    }
    @IsTest static void assertBeforePart() { thrown('asb', 'part'); }
    @IsTest static void assertBeforeAll() { thrown('asb', 'statement'); }
    @IsTest static void assertAfterPart() { thrown('asa', 'part'); }
    @IsTest static void assertAfterAll() { thrown('asa', 'statement'); }
    @IsTest static void assertAfterTwo() { thrownTwo('asa', 'all'); }
    @IsTest static void flowFaultPart() { thrown('fx', 'part'); }
    @IsTest static void flowFaultAll() { thrown('fx', 'statement'); }
    @IsTest static void flowFaultTwo() { thrownTwo('fx', 'all'); }
    @IsTest static void flowApexPart() { thrown('fi', 'part'); }
    @IsTest static void flowApexAll() { thrown('fi', 'statement'); }
    @IsTest static void flowApexTwo() { thrownTwo('fi', 'all'); }
    @IsTest static void parentRefusedPart() { thrown('pe', 'part'); }
    @IsTest static void parentRefusedAll() { thrown('pe', 'statement'); }
    @IsTest static void parentRefusedTwo() { thrownTwo('pe', 'all'); }
    @IsTest static void parentThrownPart() { thrown('px', 'part'); }
    @IsTest static void parentThrownAll() { thrown('px', 'statement'); }
    @IsTest static void parentThrownTwo() { thrownTwo('px', 'all'); }
    @IsTest static void throwingPart() { each(new List<String>{'n:nob s:boom', 's:nob n:boom', 's:boom n:boom n', 'n:boom s:boom s'}, new List<String>{'part'}); }
    // Upserts of both kinds inside a trigger.
    static void nest(List<String> shapes, List<String> hows, String child, String childHow) {
        ready();
        System.runAs(new User(Id = UserInfo.getUserId())) {
            for (String shape : shapes) for (String how : hows) {
                List<L2Row__c> l = rows(shape);
                L2UgLog.nested = rows(child); L2UgLog.nestedHow = childHow;
                one(shape + ' > ' + child + ' ' + childHow, l, how);
                L2UgLog.nested = null;
            }
        }
        done();
    }
    static final List<String> SHAPES = new List<String>{'n:va', 's:va', 's n:va', 's:va n'};
    @IsTest static void nestedGoodPart() { nest(SHAPES, new List<String>{'part'}, 's n', 'all'); }
    @IsTest static void nestedGoodAll() { nest(SHAPES, new List<String>{'statement'}, 's n', 'all'); }
    @IsTest static void nestedGoodSave() { nest(new List<String>{'n:va', 's:va'}, new List<String>{'save'}, 's n', 'statement'); }
    @IsTest static void nestedGoodInsert() { nest(new List<String>{'n:va', 'n:va n'}, new List<String>{'insert'}, 'n s n', 'all ext'); }
    @IsTest static void nestedSavePart() { nest(new List<String>{'n:va', 'n:va n'}, new List<String>{'insert'}, 's n n:noa', 'part'); }
    @IsTest static void nestedBothPart() { nest(SHAPES, new List<String>{'part'}, 's:nob n:noa', 'statement'); }
    @IsTest static void nestedBothAll() { nest(SHAPES, new List<String>{'statement'}, 's:nob n:noa', 'all'); }
    @IsTest static void nestedBothInsert() { nest(new List<String>{'n:va', 'n:va n'}, new List<String>{'insert'}, 'n:nob s:nob', 'statement'); }
    @IsTest static void nestedThrownInsert() { nest(new List<String>{'n:va', 'n:va n'}, new List<String>{'insert'}, 'n:nob s:boom', 'statement'); }
    @IsTest static void nestedThrownPart() { nest(new List<String>{'n:va', 's n:va'}, new List<String>{'part'}, 's:boom n', 'all'); }
    @IsTest static void nestedUncaught() { nest(new List<String>{'n:vt'}, new List<String>{'part', 'statement', 'insert'}, 's:nob n:noa', 'statement'); }
    @IsTest static void nestedUncaughtBoth() { nest(new List<String>{'s n:vt', 's:vt n'}, new List<String>{'part', 'statement'}, 's:nob n:noa', 'statement'); }
    // Refusals and exceptions in both rounds of 402 rows.
    static void big(Map<Integer, String> modes, List<String> hows) {
        ready(); L2UfLog.brief = true;
        System.runAs(new User(Id = UserInfo.getUserId())) { for (String how : hows) one('402 ' + JSON.serialize(modes).replaceAll('"', ''), many(402, modes), how); }
        done();
    }
    static final List<String> BOTH = new List<String>{'part', 'statement'};
    @IsTest static void bigNewStored() { big(new Map<Integer, String>{1 => 'nob', 300 => 'nob'}, BOTH); }
    @IsTest static void bigStoredNew() { big(new Map<Integer, String>{0 => 'noa', 301 => 'noa'}, BOTH); }
    @IsTest static void bigNewNew() { big(new Map<Integer, String>{1 => 'noa', 301 => 'nob'}, BOTH); }
    @IsTest static void bigEveryGroup() { big(new Map<Integer, String>{0 => 'nob', 1 => 'noa', 300 => 'noa', 301 => 'nob', 400 => 'nob', 401 => 'nob'}, BOTH); }
    @IsTest static void bigThrown() { big(new Map<Integer, String>{1 => 'nob', 300 => 'boom'}, BOTH); }
    // Matches on a field that is not unique, and two rows of the list with one key.
    static void keys(String kind, List<String> hows) {
        ready();
        System.runAs(new User(Id = UserInfo.getUserId())) {
            for (String how : hows) {
                List<L2Row__c> l = new List<L2Row__c>(), old = new List<L2Row__c>();
                if (kind == 'order') old = rows('s n s n');
                else if (kind == 'refused') old = rows('s:nob n s n:noa');
                else if (kind == 'two stored') { old = rows('s n s'); L2Row__c more = rows('s')[0]; L2UfLog.off = true; update new L2Row__c(Id = more.Id, ExtN__c = old[0].ExtN__c); L2UfLog.off = false; }
                else if (kind == 'twin new') { old = rows('n s n n'); old[2].Ext__c = old[0].Ext__c; old[2].ExtN__c = old[0].ExtN__c; }
                else if (kind == 'twin stored') { old = rows('s n s'); old.add(old[0].clone(false)); old[3].Name = 'twin'; old[3].Amount__c = 20; }
                else if (kind == 'far twin') { old = many(202, new Map<Integer, String>()); old[201].Ext__c = old[1].Ext__c; old[201].ExtN__c = old[1].ExtN__c; L2UfLog.brief = true; }
                for (L2Row__c r : old) { L2Row__c c = new L2Row__c(Name = r.Name, Mode__c = r.Mode__c, Amount__c = r.Amount__c); if (r.Id == null) c.Parent__c = r.Parent__c; if (how.endsWith('extn')) { c.ExtN__c = r.ExtN__c; } else c.Ext__c = r.Ext__c; l.add(c); }
                one(kind, l, how);
            }
        }
        done();
    }
    static final List<String> KEYN = new List<String>{'part extn', 'all extn'};
    static final List<String> KEYU = new List<String>{'part ext', 'all ext'};
    @IsTest static void keyOrder() { keys('order', new List<String>{'part extn', 'all extn', 'statement extn'}); }
    @IsTest static void keyRefused() { keys('refused', KEYN); }
    @IsTest static void keyTwoStored() { keys('two stored', KEYN); }
    @IsTest static void keyTwinNew() { keys('twin new', KEYN); }
    @IsTest static void keyTwinNewUnique() { keys('twin new', KEYU); }
    @IsTest static void keyTwinStored() { keys('twin stored', KEYN); }
    @IsTest static void keyTwinStoredUnique() { keys('twin stored', KEYU); }
    @IsTest static void keyFarTwin() { keys('far twin', KEYN); }
    @IsTest static void keyFarTwinUnique() { keys('far twin', KEYU); }
    // A savepoint taken before an upsert, used by the trigger of a later one.
    static void after(String first, String how, String mode) {
        ready();
        System.runAs(new User(Id = UserInfo.getUserId())) {
            for (String shape : new List<String>{'n s', 'n', 's s'}) {
                List<L2Row__c> l = rows(shape);
                L2UfLog.outside = Database.setSavepoint();
                go('first ' + shape, l, first == 'plain' ? (l[0].Id == null ? 'insert' : 'update') : first);
                for (L2Row__c r : l) { r.Mode__c = mode; r.Amount__c = 7; }
                go('second ' + shape, l, how);
                try { Database.rollback(L2UfLog.outside); out.add('rolled back rows ' + [SELECT COUNT() FROM L2Row__c]); } catch (Exception e) { out.add(e.getTypeName() + ' ' + e.getMessage()); }
                Database.rollback(sp);
            }
        }
        done();
    }
    @IsTest static void savepointThenPart() { after('part', 'part', 'spn'); }
    @IsTest static void savepointThenStatement() { after('statement', 'statement', 'spn'); }
    @IsTest static void savepointThenUpdate() { after('statement', 'update', 'spn'); }
    @IsTest static void savepointThenInsert() {
        ready();
        System.runAs(new User(Id = UserInfo.getUserId())) {
            for (String how : new List<String>{'insert', 'save'}) for (String shape : new List<String>{'n:spn', 'n:sp n', 'n:spx'}) {
                List<L2Row__c> l = rows(shape);
                L2UfLog.outside = Database.setSavepoint();
                L2UfLog.off = true; insert new L2Mark__c(Name = 'x'); L2UfLog.off = false;
                go(shape, l, how);
                try { Database.rollback(L2UfLog.outside); out.add('rolled back rows ' + [SELECT COUNT() FROM L2Row__c] + ' marks ' + [SELECT COUNT() FROM L2Mark__c]); } catch (Exception e) { out.add(e.getTypeName() + ' ' + e.getMessage()); }
                Database.rollback(sp);
            }
        }
        done();
    }
    // Stored rows of a list whose order is not the order of their Ids.
    @IsTest static void storedOrder() {
        ready();
        System.runAs(new User(Id = UserInfo.getUserId())) {
            for (String how : new List<String>{'part', 'statement', 'part ext', 'part extn', 'save'}) for (String shape : new List<String>{'s s s', 's n s s:noa'}) {
                if (how == 'save' && shape != 's s s') continue;
                List<L2Row__c> l = rows(shape), turned = new List<L2Row__c>();
                for (Integer i = l.size() - 1; i >= 0; i--) { L2Row__c r = l[i]; if (how.contains('ext') && r.Id != null) r = new L2Row__c(Name = r.Name, Mode__c = r.Mode__c, Amount__c = r.Amount__c, Ext__c = r.Ext__c, ExtN__c = r.ExtN__c); turned.add(r); }
                one('turned ' + shape, turned, how);
            }
        }
        done();
    }
    @IsTest static void storedOrderDelete() {
        ready();
        System.runAs(new User(Id = UserInfo.getUserId())) {
            List<L2Row__c> l = rows('s s s');
            L2UfLog.off = true; delete l; L2UfLog.off = false;
            for (String how : new List<String>{'part', 'statement'}) { List<L2Row__c> turned = new List<L2Row__c>{l[2], rows('n')[0], rows('s')[0], l[0]}; go('deleted', turned, how); }
        }
        done();
    }
    @IsTest static void savepointThenRefused() { after('statement', 'statement', 'sp'); }
    @IsTest static void savepointThenRefusedPart() { after('part', 'part', 'sp'); }
    static void kept(List<String> hows) {
        ready();
        System.runAs(new User(Id = UserInfo.getUserId())) {
            for (String how : hows) for (String shape : new List<String>{'n:svm s:svr', 'n:svm n:svr', 'n:svm s', 'n:svi s:svi'}) {
                L2UgLog.made = null;
                go(shape, rows(shape), how);
                if (L2UgLog.made != null) { insert new L2Mark__c(Name = 'later'); try { Database.rollback(L2UgLog.made); out.add('rolled back rows ' + [SELECT COUNT() FROM L2Row__c] + ' marks ' + [SELECT COUNT() FROM L2Mark__c]); } catch (Exception e) { out.add(e.getTypeName() + ' ' + e.getMessage()); } }
                L2UfLog.events.clear();
                Database.rollback(sp);
            }
        }
        done();
    }
    @IsTest static void savepointKeptPart() { kept(new List<String>{'part'}); }
    @IsTest static void savepointKeptAll() { kept(new List<String>{'statement'}); }
    // One row with the unique values of one or two stored rows. a, u, e: Auniq__c, Uniq__c, Ext__c; the digit is the stored row.
    static void unique(List<String> forms, List<String> hows, Boolean stored) {
        ready(); named = true;
        System.runAs(new User(Id = UserInfo.getUserId())) {
            for (String form : forms) for (String how : hows) {
                List<L2Row__c> old = rows(stored ? 's s s s' : 's s s');
                L2UfLog.off = true;
                List<L2Row__c> set3 = new List<L2Row__c>();
                for (Integer i = 0; i < 3; i++) { old[i].Uniq__c = 'u' + i; old[i].Auniq__c = 'a' + i; set3.add(new L2Row__c(Id = old[i].Id, Name = 'old' + i, Uniq__c = 'u' + i, Auniq__c = 'a' + i)); }
                update set3; L2UfLog.off = false;
                L2Row__c r = stored ? new L2Row__c(Id = old[3].Id) : new L2Row__c(Name = 'n', Parent__c = parents.get('p').Id);
                for (String f : form.split(' ')) { L2Row__c o = old[Integer.valueOf(f.right(1))]; if (f.startsWith('a')) r.Auniq__c = o.Auniq__c; else if (f.startsWith('u')) r.Uniq__c = o.Uniq__c; else r.Ext__c = o.Ext__c; }
                go('unique ' + form, new List<L2Row__c>{r}, how); L2UfLog.events.clear();
                Database.rollback(sp);
            }
        }
        for (Integer i = 0; i < out.size(); i++) out[i] = out[i].substringBefore(' | limits');
        done();
    }
    static final List<String> FORMS = new List<String>{'u0', 'e0', 'a0', 'a0 u0', 'u0 e0', 'a0 u0 e0', 'a0 u1', 'a1 u0', 'u0 e1', 'u1 e0', 'a0 u1 e2', 'a2 u1 e0'};
    @IsTest static void uniqueNew() { unique(FORMS, new List<String>{'save'}, false); }
    @IsTest static void uniqueStored() { unique(FORMS, new List<String>{'save'}, true); }
    @IsTest static void uniqueUpsert() { unique(new List<String>{'a0 u0 e0', 'a0 u1 e2', 'a2 u1 e0'}, new List<String>{'part', 'statement'}, false); }
    // The order of several parents in the roll-up triggers.
    @IsTest static void parentOrder() { each(new List<String>{'n@pc n@pa n@pb', 's@pb s@pc s@pa', 'n@pb n@pa', 's@pb s@pa'}, new List<String>{'save'}); }
    @IsTest static void parentOrderBoth() { each(new List<String>{'n@pc s@pb n@pa s@pa', 's@pc n@pb s@pb n@pa n@pc'}, new List<String>{'part', 'statement'}); }
    // Lists of one kind, refused like the groups of a mixed list.
    @IsTest static void oneKindSave() { each(new List<String>{'n n:noa', 'n n:nob', 'n:noa', 's s:noa', 's s:nob', 'n n:boom', 's s@pe'}, new List<String>{'save'}); }
    @IsTest static void oneKindPart() { each(new List<String>{'n n:noa', 'n n:nob', 'n:noa', 's s:noa', 's s:nob', 'n n:boom', 's s@pe'}, new List<String>{'part'}); }
    @IsTest static void oneKindStatement() { each(new List<String>{'n n:noa', 'n n:nob', 's s:noa', 's s:nob', 'n n:boom', 's s@pe', 'n n@pe'}, new List<String>{'statement'}); }
    @IsTest static void oneKindInsert() { each(new List<String>{'n n:noa', 'n n:nob', 'n n@pe', 'n n:fx'}, new List<String>{'insert'}); }
    @IsTest static void oneKindUpdate() { each(new List<String>{'s s:noa', 's s:nob', 's s@pe', 's s:fx'}, new List<String>{'update'}); }
    static void bigOne(String how) {
        ready(); L2UfLog.brief = true;
        System.runAs(new User(Id = UserInfo.getUserId())) {
            for (String kind : new List<String>{'n', 's'}) {
                List<String> s = new List<String>();
                for (Integer i = 0; i < 202; i++) s.add(kind + (i == 1 || i == 201 ? ':noa' : ''));
                one('202 ' + kind, rows(String.join(s, ' ')), how);
            }
        }
        done();
    }
    @IsTest static void bigOnePart() { bigOne('part'); }
    @IsTest static void bigOneStatement() { bigOne('statement'); }
    @IsTest static void bigOneSave() { bigOne('save'); }
    @IsTest static void latePart() { each(new List<String>{'n:late n:late n s', 'n:late n:late n:late n s', 's:late s:late s:late s n', 'n:late n:late n:late'}, new List<String>{'part'}); }
    @IsTest static void lateSave() { each(new List<String>{'n:late n:late n', 'n:late n:late n:late n'}, new List<String>{'save'}); }
    @IsTest static void lateStatement() { each(new List<String>{'n:late n:late n s:late s'}, new List<String>{'statement'}); }
    @IsTest static void savepointNested() { each(new List<String>{'n:svb s', 'n:svn s', 'n:svo s', 's:svn'}, new List<String>{'part', 'statement'}); }
    @IsTest static void savepointNestedInsert() { each(new List<String>{'n:svb', 'n:svn', 'n:svo'}, new List<String>{'insert'}); }
    @IsTest static void savepointDelete() {
        ready();
        L2UfLog.off = true; L2Mark__c m = new L2Mark__c(Name = 'm'); insert m;
        L2UfLog.outside = Database.setSavepoint();
        insert new L2Mark__c(Name = 'x'); L2UfLog.off = false;
        delete m; undelete m;
        out.add('delete=' + String.join(L2UfLog.events, ', ') + ' marks ' + [SELECT COUNT() FROM L2Mark__c]);
        Database.rollback(L2UfLog.outside); out.add('marks ' + [SELECT COUNT() FROM L2Mark__c]);
        done();
    }
    // A rule refusal keeps the trigger refusals of the other rows of its group.
    @IsTest static void longName() {
        ready();
        System.runAs(new User(Id = UserInfo.getUserId())) {
            for (String how : new List<String>{'part', 'statement'}) for (String shape : new List<String>{'n n:nob n s', 's s:noa s n', 'n n:noa n:boom s'}) { List<L2Row__c> l = rows(shape); l[0].Name = 'x'.repeat(81); one('long ' + shape, l, how); }
        }
        done();
    }
    // An object without a parent.
    @IsTest static void markOrder() {
        ready();
        for (String how : new List<String>{'update', 'part', 'upsert', 'insert'}) {
            L2UfLog.off = true; List<L2Mark__c> m = new List<L2Mark__c>{new L2Mark__c(Name = 'a'), new L2Mark__c(Name = 'b'), new L2Mark__c(Name = 'c')}; insert m; L2UfLog.off = false;
            List<L2Mark__c> l = new List<L2Mark__c>{m[2], new L2Mark__c(Name = 'y'), m[0], new L2Mark__c(Name = 'x'), m[1]};
            if (how == 'update') update new List<L2Mark__c>{m[2], m[0], m[1]};
            else if (how == 'part') Database.upsert(l, false);
            else if (how == 'insert') insert new List<L2Mark__c>{l[1], l[3]};
            else upsert l;
            out.add(how + '=' + String.join(L2UfLog.events, ', ')); L2UfLog.events.clear();
            Database.rollback(sp);
        }
        done();
    }
}

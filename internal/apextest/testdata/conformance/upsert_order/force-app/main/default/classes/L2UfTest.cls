@IsTest
private class L2UfTest {
    static List<String> out = new List<String>();
    static System.Savepoint sp;
    static L2Parent__c parent;
    static Integer key = 0;
    static Boolean queries = false;
    static Boolean uniq = false;
    static Boolean errors = false;
    static String clean(String m) { return m.replaceAll('\\b(?=\\w*\\d)[a-zA-Z0-9]{15}([A-Z0-5]{3})?\\b', '<id>'); }
    // One letter per row: n new, s stored. A colon gives its mode.
    static List<L2Row__c> rows(String shape) {
        List<L2Row__c> l = new List<L2Row__c>(), stored = new List<L2Row__c>();
        for (String part : shape.split(' ')) {
            List<String> p = part.split(':');
            L2Row__c r = new L2Row__c(Name = p[0] + l.size(), Ext__c = 'k' + (key++), Parent__c = parent.Id, Amount__c = 1);
            l.add(r); if (p[0] == 's') stored.add(r);
        }
        L2UfLog.off = true; insert stored; L2UfLog.off = false;
        Integer i = 0;
        for (String part : shape.split(' ')) { List<String> p = part.split(':'); if (p.size() > 1) l[i].Mode__c = p[1]; if (p[0] == 's') l[i].Amount__c = 10; i++; }
        return l;
    }
    static void go(String n, List<L2Row__c> l, String how) {
        List<String> s = new List<String>(); Integer i = 0, good = 0, st = Limits.getDmlStatements(), dr = Limits.getDmlRows(), qs = Limits.getQueries();
        List<Database.UpsertResult> done;
        try {
            if (how == 'statement') upsert l;
            else if (how == 'statement ext') upsert l Ext__c;
            else if (how == 'save') { for (Database.SaveResult r : l[0].Id == null ? Database.insert(l, false) : Database.update(l, false)) s.add(r.isSuccess() ? 'ok' : '' + r.getErrors()[0].getStatusCode()); }
            else if (how.endsWith('ext')) {
                List<L2Row__c> byKey = new List<L2Row__c>();
                for (L2Row__c r : l) byKey.add(r.Id == null ? r : new L2Row__c(Name = r.Name, Ext__c = r.Ext__c, Mode__c = r.Mode__c, Amount__c = r.Amount__c));
                if (uniq) for (Integer x = 0; x < l.size(); x++) byKey[x].Uniq__c = l[x].Uniq__c;
                l = byKey;
                done = Database.upsert(l, L2Row__c.Ext__c, how.startsWith('all'));
            } else done = Database.upsert(l, how == 'all');
            if (done != null) for (Database.UpsertResult r : done) {
                if (r.isSuccess()) good++;
                if (l.size() < 10 || !r.isSuccess()) s.add(i + ':' + (r.isSuccess() ? 'ok' + (r.isCreated() ? ' new' : '') : (r.getId() == null ? '' : 'id ') + r.getErrors()[0].getStatusCode() + ' ' + r.getErrors()[0].getMessage()));
                i++;
            }
        } catch (Exception e) { s.add(clean(e.getTypeName() + ' ' + e.getMessage())); if (e instanceof DmlException) s.add('index ' + ((DmlException) e).getDmlIndex(0) + ' of ' + ((DmlException) e).getNumDml()); if (errors && e instanceof DmlException) for (Integer x = 0; x < ((DmlException) e).getNumDml(); x++) s.add('error ' + ((DmlException) e).getDmlIndex(x) + ' ' + ((DmlException) e).getDmlStatusCode(x) + ' ' + clean(((DmlException) e).getDmlMessage(x))); }
        String ids = '';
        for (L2Row__c r : l) ids += r.Id == null ? '-' : 'i';
        s.add('limits ' + (Limits.getDmlStatements() - st) + '/' + (Limits.getDmlRows() - dr) + (l.size() < 10 ? ' ids ' + ids : '') + (queries ? ' queries ' + (Limits.getQueries() - qs) : ''));
        List<L2Row__c> now = [SELECT Name, Amount__c, Seen__c FROM L2Row__c ORDER BY Name];
        if (l.size() < 10) for (L2Row__c r : now) s.add(r.Name + '=' + r.Amount__c + (r.Seen__c == null ? '' : '~' + r.Seen__c)); else s.add('good ' + good + ' stored ' + now.size());
        s.add('total ' + [SELECT Total__c FROM L2Parent__c].Total__c + ' marks ' + [SELECT COUNT() FROM L2Mark__c]);
        s.add('events ' + String.join(L2UfLog.events, ', ')); L2UfLog.events.clear(); L2UfLog.runs = 0;
        out.add(n + ' ' + how + '=' + String.join(s, ' | '));
        Database.rollback(sp);
    }
    static void ready() {
        User me = new User(Id = UserInfo.getUserId());
        System.runAs(me) { insert new PermissionSetAssignment(AssigneeId = me.Id, PermissionSetId = [SELECT Id FROM PermissionSet WHERE Name = 'L2Ups'].Id); }
        L2UfLog.off = true; parent = new L2Parent__c(Name = 'p'); insert parent; L2UfLog.off = false;
        sp = Database.setSavepoint();
    }
    static void done() { System.assert(false, String.join(out, '\n')); }
    static void each(List<String> shapes, List<String> hows) {
        System.runAs(new User(Id = UserInfo.getUserId())) {
            for (String shape : shapes) for (String how : hows) go(shape, rows(shape), how);
        }
        done();
    }
    @IsTest static void orderPart() { ready(); each(new List<String>{'n s n s', 'n n s s', 's s n n', 's n'}, new List<String>{'part'}); }
    @IsTest static void orderAll() { ready(); each(new List<String>{'n s n s', 'n n s s', 's s n n', 's n'}, new List<String>{'all'}); }
    @IsTest static void ways() { ready(); each(new List<String>{'s n s'}, new List<String>{'statement', 'statement ext', 'part ext', 'all ext'}); }
    @IsTest static void single() { ready(); each(new List<String>{'n', 's'}, new List<String>{'part', 'statement'}); }
    @IsTest static void failPart() { ready(); each(new List<String>{'s n:nob n', 's n:noa n', 's:nob s n', 's:noa s n'}, new List<String>{'part'}); }
    @IsTest static void failAll() { ready(); each(new List<String>{'s n:nob n', 's n:noa n', 's:nob s n', 's:noa s n'}, new List<String>{'all'}); }
    @IsTest static void failBoth() { ready(); each(new List<String>{'s:noa s n:noa n', 'n:noa s:noa', 's:nob n:noa', 'n:nob s:nob'}, new List<String>{'part', 'statement'}); }
    @IsTest static void thrown() { ready(); each(new List<String>{'s n:boom n', 's:boom n'}, new List<String>{'part', 'all'}); }
    @IsTest static void flowBefore() { ready(); each(new List<String>{'s:fb n:fb'}, new List<String>{'part', 'all'}); }
    @IsTest static void flowAfter() { ready(); each(new List<String>{'s:fa n:fa', 's:fa n:fa n:noa'}, new List<String>{'part', 'all'}); }
    @IsTest static void workflow() { ready(); each(new List<String>{'s:wf n:wf', 's:wf n:wf n:noa'}, new List<String>{'part', 'all'}); }
    static List<L2Row__c> many(Integer size, Integer newRows, Integer refused) {
        // newRows: 0 alternates, otherwise so many new ones come first (below 0: last).
        String shape = '';
        for (Integer i = 0; i < size; i++) shape += (i == 0 ? '' : ' ') + ((newRows == 0 ? Math.mod(i, 2) == 1 : newRows > 0 ? i < newRows : i >= size + newRows) ? 'n' : 's') + (i == refused ? ':noa' : '');
        return rows(shape);
    }
    @IsTest static void chunks() {
        ready(); L2UfLog.brief = true;
        System.runAs(new User(Id = UserInfo.getUserId())) {
            go('alternate300', many(300, 0, -1), 'part');
            go('alternate300', many(300, 0, -1), 'statement');
            go('alternate450', many(450, 0, -1), 'part');
            go('new210stored40', many(250, 210, -1), 'part');
            go('stored40new210', many(250, -210, -1), 'part');
        }
        done();
    }
    @IsTest static void chunksRefused() {
        ready(); L2UfLog.brief = true;
        System.runAs(new User(Id = UserInfo.getUserId())) {
            go('alternate300new1', many(300, 0, 1), 'part');
            go('alternate300stored250', many(300, 0, 250), 'part');
            go('alternate300new1', many(300, 0, 1), 'all');
            go('alternate300stored250', many(300, 0, 250), 'all');
        }
        done();
    }
    static void savepoints(String how) {
        ready();
        System.runAs(new User(Id = UserInfo.getUserId())) {
            for (String shape : new List<String>{'n:sp', 's n:sp', 's n:spn', 's:sp n', 's n:spx'}) {
                List<L2Row__c> l = rows(shape);
                L2UfLog.outside = Database.setSavepoint();
                L2UfLog.off = true; insert new L2Mark__c(Name = 'x'); L2UfLog.off = false;
                go(shape, l, how);
            }
        }
        done();
    }
    @IsTest static void savepointPart() { savepoints('part'); }
    @IsTest static void savepointAll() { savepoints('all'); }
    static void nest(String shape, List<L2Row__c> l, String how, List<L2Row__c> child, String childHow) {
        L2UfLog.nested = child; L2UfLog.nestedHow = childHow;
        go(shape, l, how);
        L2UfLog.nested = null;
    }
    @IsTest static void nestedTotal() {
        ready();
        System.runAs(new User(Id = UserInfo.getUserId())) {
            for (String shape : new List<String>{'n:upa', 's n:upa', 's:upa n'}) for (String child : new List<String>{'n n:noa', 's n n:noa', 's:noa n', 's n'}) {
                List<L2Row__c> l = rows(shape);
                nest(shape + ' > ' + child, l, 'part', rows(child), 'id');
            }
        }
        done();
    }
    @IsTest static void nestedKey() {
        ready();
        System.runAs(new User(Id = UserInfo.getUserId())) {
            for (String how : new List<String>{'part', 'all', 'part ext', 'all ext'}) {
                List<L2Row__c> l = rows('s n:upb n');
                nest('s n:upb n > key 2', l, how, new List<L2Row__c>{new L2Row__c(Name = 'x', Parent__c = parent.Id, Ext__c = l[2].Ext__c, Amount__c = 5)}, 'ext');
                l = rows('n:upa s');
                nest('n:upa s > new key 1', l, how, new List<L2Row__c>{new L2Row__c(Id = l[1].Id, Ext__c = 'moved')}, 'id');
                l = rows('n:upa s');
                nest('n:upa s > delete 1', l, how, new List<L2Row__c>{new L2Row__c(Id = l[1].Id)}, 'delete');
            }
        }
        done();
    }
    static void nestedChunk(String how) {
        ready(); L2UfLog.brief = true;
        System.runAs(new User(Id = UserInfo.getUserId())) {
            List<L2Row__c> l = many(201, 0, -1);
            l[1].Mode__c = 'upa'; l.add(new L2Row__c(Name = 'n201', Parent__c = parent.Id, Ext__c = 'last', Amount__c = 1));
            nest('alternate201n > key 201', l, how, new List<L2Row__c>{new L2Row__c(Name = 'x', Parent__c = parent.Id, Ext__c = 'last', Amount__c = 5)}, 'ext');
        }
        done();
    }
    @IsTest static void nestedChunkPart() { nestedChunk('part ext'); }
    @IsTest static void nestedChunkAll() { nestedChunk('all ext'); }
    static void swaps(String shape, Integer a, Integer b, List<String> hows) {
        // Row a takes the value of row b, which takes the value of a (new rows had none).
        for (String how : hows) {
            List<L2Row__c> l = shape.isNumeric() ? many(Integer.valueOf(shape), -1, -1) : rows(shape);
            if (shape.isNumeric() && b == 200) l.add(rows('s')[0]);
            L2UfLog.off = true;
            List<L2Row__c> prior = new List<L2Row__c>();
            if (l[a].Id != null) prior.add(new L2Row__c(Id = l[a].Id, Uniq__c = 'ua'));
            if (l[b].Id != null) prior.add(new L2Row__c(Id = l[b].Id, Uniq__c = 'ub'));
            update prior; L2UfLog.off = false;
            l[a].Uniq__c = 'ub'; l[b].Uniq__c = l[a].Id == null ? 'uc' : 'ua';
            go(shape + ' swap ' + a + ' ' + b, l, how);
        }
    }
    @IsTest static void swapSmall() {
        ready(); uniq = true;
        System.runAs(new User(Id = UserInfo.getUserId())) {
            List<String> hows = new List<String>{'part', 'all', 'all ext'};
            swaps('s s', 0, 1, hows); swaps('s s n', 0, 1, hows); swaps('n s', 0, 1, hows); swaps('s n', 1, 0, hows);
        }
        done();
    }
    @IsTest static void swapChunks() {
        ready(); uniq = true; L2UfLog.brief = true;
        System.runAs(new User(Id = UserInfo.getUserId())) {
            swaps('200', 0, 200, new List<String>{'part', 'all'});
        }
        done();
    }
    @IsTest static void workflowOne() { ready(); each(new List<String>{'s:wf', 's:wf s:wf', 'n:wf', 'n:wf n'}, new List<String>{'part', 'statement', 'save'}); }
    @IsTest static void workflowOld() { ready(); L2UfLog.olds = true; each(new List<String>{'s:noa s:wf', 's:noa s:wf n', 's:noa n:wf s:wf'}, new List<String>{'all', 'part'}); }
    @IsTest static void idsByKey() { ready(); each(new List<String>{'s n:nob', 's n:noa', 's:nob n', 's:noa n', 's s:nob'}, new List<String>{'all ext', 'part ext'}); }
    @IsTest static void noKey() {
        ready();
        System.runAs(new User(Id = UserInfo.getUserId())) {
            for (String how : new List<String>{'part ext', 'all ext'}) { List<L2Row__c> l = rows('n s n'); l[0].Ext__c = null; go('n without key s n', l, how); }
            L2UfLog.brief = true;
            List<L2Row__c> l = many(201, -1, -1); l[0] = new L2Row__c(Name = 'n0', Parent__c = parent.Id, Amount__c = 1);
            go('201 n without key s199 n', l, 'part ext');
        }
        done();
    }
    @IsTest static void queryThrown() { ready(); queries = true; each(new List<String>{'n:qboom', 's n:qboom', 's:qboom n', 's n:qboom n', 's n:nob'}, new List<String>{'part', 'all'}); }
    @IsTest static void refusedNewThrownStored() { ready(); errors = true; each(new List<String>{'n:nob s:boom', 'n:noa s:boom'}, new List<String>{'statement', 'all'}); }
    @IsTest static void refusedStoredThrownNew() { ready(); errors = true; each(new List<String>{'s:nob n:boom', 's:noa n:boom'}, new List<String>{'statement', 'all'}); }
    @IsTest static void thrownStoredRefusedNew() { ready(); errors = true; each(new List<String>{'s:boom n:nob', 's:boom n:noa'}, new List<String>{'statement', 'all'}); }
    @IsTest static void refusedNewThrownBefore() { ready(); errors = true; each(new List<String>{'n:nob s:qboom', 's:nob n:qboom'}, new List<String>{'statement', 'all'}); }
    @IsTest static void thrownBoth() { ready(); errors = true; each(new List<String>{'n:boom s:boom', 's:boom n:boom'}, new List<String>{'statement', 'all'}); }
    @IsTest static void thrownNewRefusedStored() { ready(); errors = true; each(new List<String>{'n:boom s:nob', 'n:qboom s:nob'}, new List<String>{'statement', 'all'}); }
}

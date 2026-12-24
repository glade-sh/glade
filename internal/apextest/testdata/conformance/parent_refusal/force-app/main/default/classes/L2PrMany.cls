@IsTest
private class L2PrMany {
    @TestSetup static void access() {
        User me = new User(Id = UserInfo.getUserId());
        System.runAs(me) { insert new PermissionSetAssignment(AssigneeId = me.Id, PermissionSetId = [SELECT Id FROM PermissionSet WHERE Name = 'L2Pr'].Id); }
    }
    static String clean(String m) { return m.replaceAll('[a-zA-Z0-9]{15,18}', '<id>').replace('\n', ' ').left(200); }
    // 201 rows of A and B in one list, chunks of 200 and 1. B holds 17 and is refused by mode.
    static void many(String mode, Integer lim, String first, String last) {
        List<String> out = new List<String>();
        System.runAs(new User(Id = UserInfo.getUserId())) {
            Savepoint start = Database.setSavepoint();
            for (String op : new List<String>{'insert', 'update', 'upsert', 'delete'}) for (Boolean all : new List<Boolean>{false, true}) {
                L2PrLog.off = true;
                L2PrTop__c t = new L2PrTop__c(Name = 'T'); insert t;
                Map<String, L2PrMid__c> m = new Map<String, L2PrMid__c>{'A' => new L2PrMid__c(Name = 'A', Top__c = t.Id), 'B' => new L2PrMid__c(Name = 'B', Top__c = t.Id)}; insert m.values();
                insert new List<L2PrLine__c>{new L2PrLine__c(Name = 'a', Mid__c = m.get('A').Id, Amount__c = 17), new L2PrLine__c(Name = 'b', Mid__c = m.get('B').Id, Amount__c = 17)};
                List<L2PrLine__c> l = new List<L2PrLine__c>();
                for (Integer i = 0; i < 201; i++) l.add(new L2PrLine__c(Name = 'z' + i, Mid__c = m.get(i < 200 ? first : last).Id, Amount__c = 1));
                if (op == 'update' || op == 'delete') insert l;
                if (op == 'update') for (L2PrLine__c x : l) x.Amount__c = 2;
                L2PrMid__c b = [SELECT Sum__c FROM L2PrMid__c WHERE Name = 'B']; b.Mode__c = mode; b.Limit__c = lim == null ? b.Sum__c : lim; b.Low__c = b.Limit__c == lim ? 0 : b.Limit__c; update b;
                L2PrLog.events = new List<String>(); L2PrLog.off = false;
                List<String> s = new List<String>();
                try {
                    if (op == 'insert') for (Database.SaveResult r : Database.insert(l, all)) s.add(r.isSuccess() ? 'ok' : 'no ' + r.getErrors()[0].getStatusCode() + ' ' + clean(r.getErrors()[0].getMessage()));
                    if (op == 'update') for (Database.SaveResult r : Database.update(l, all)) s.add(r.isSuccess() ? 'ok' : 'no ' + r.getErrors()[0].getStatusCode() + ' ' + clean(r.getErrors()[0].getMessage()));
                    if (op == 'upsert') for (Database.UpsertResult r : Database.upsert(l, all)) s.add(r.isSuccess() ? 'ok' : 'no ' + r.getErrors()[0].getStatusCode() + ' ' + clean(r.getErrors()[0].getMessage()));
                    if (op == 'delete') for (Database.DeleteResult r : Database.delete(l, all)) s.add(r.isSuccess() ? 'ok' : 'no ' + r.getErrors()[0].getStatusCode() + ' ' + clean(r.getErrors()[0].getMessage()));
                } catch (DmlException e) { s.add('THROWN ' + clean(e.getMessage()) + ' rows ' + e.getNumDml() + ' first ' + e.getDmlIndex(0) + ' last ' + e.getDmlIndex(e.getNumDml() - 1)); }
                L2PrLog.off = true;
                List<String> brief = new List<String>(); Integer n = 0;
                for (Integer i = 0; i < s.size(); i++) { n++; if (i + 1 == s.size() || s[i + 1] != s[i]) { brief.add(n + 'x ' + s[i]); n = 0; } }
                Integer ids = 0; for (L2PrLine__c x : l) if (x.Id != null) ids++;
                String line = (all ? 'all ' : 'part ') + op + '=' + String.join(L2PrLog.events, '; ') + ' = ' + String.join(brief, '; ') + ' ids ' + ids + ' |';
                for (L2PrMid__c x : [SELECT Name, Sum__c, Cnt__c FROM L2PrMid__c ORDER BY Name]) line += ' ' + x.Name + ' ' + x.Sum__c + '/' + x.Cnt__c;
                out.add(line);
                Database.rollback(start);
            }
        }
        System.assert(false, String.join(out, '\n'));
    }
    @IsTest static void sumFirst() { many('sum', null, 'B', 'A'); }
    @IsTest static void sumBoth() { many('sum', null, 'B', 'B'); }
    @IsTest static void sumLast() { many('sum', null, 'A', 'B'); }
    @IsTest static void afterFirst() { many('after', null, 'B', 'A'); }
    @IsTest static void afterLast() { many('after', null, 'A', 'B'); }
}

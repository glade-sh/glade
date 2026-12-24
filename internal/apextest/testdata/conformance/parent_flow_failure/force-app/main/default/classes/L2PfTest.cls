@IsTest
private class L2PfTest {
    static List<String> out = new List<String>();
    @TestSetup static void access() {
        User me = new User(Id = UserInfo.getUserId());
        System.runAs(me) { insert new PermissionSetAssignment(AssigneeId = me.Id, PermissionSetId = [SELECT Id FROM PermissionSet WHERE Name = 'L2Pf'].Id); }
    }
    static String clean(String m) { return m.replaceAll('[a-zA-Z0-9]{15,18}', '<id>').replace('\n', ' ').left(600); }
    // B has the mode, A none. The flows run on updates of a parent with more than 5.
    static void go(String mode) {
        System.runAs(new User(Id = UserInfo.getUserId())) {
            Savepoint start = Database.setSavepoint();
            for (String op : mode == 'create' ? new List<String>{'insert', 'update'} : new List<String>{'insert', 'update', 'direct'}) for (Boolean all : new List<Boolean>{true, false}) {
                L2PfParent__c a = new L2PfParent__c(Name = 'A', Mark__c = 'none'), b = new L2PfParent__c(Name = 'B', Mode__c = mode); insert new List<L2PfParent__c>{a, b};
                List<L2PfRow__c> l = new List<L2PfRow__c>{new L2PfRow__c(Name = 'a', Parent__c = a.Id, Amount__c = 1), new L2PfRow__c(Name = 'b', Parent__c = b.Id, Amount__c = 1)};
                if (op != 'insert') insert l;
                for (Integer i = 0; i < 2; i++) { if (op == 'insert') l[i].Amount__c = 9; else l[i] = new L2PfRow__c(Id = l[i].Id, Amount__c = 9); }
                List<SObject> rows = l;
                if (op == 'direct') { update new L2PfParent__c(Id = b.Id, Mark__c = 'none'); update l; rows = new List<SObject>{new L2PfParent__c(Id = a.Id, Name = 'A2'), new L2PfParent__c(Id = b.Id, Name = 'B2', Mark__c = null)}; }
                String s = '';
                try {
                    for (Database.SaveResult r : op == 'insert' ? Database.insert(rows, all) : Database.update(rows, all)) { s += r.isSuccess() ? ' ok;' : ' no'; if (!r.isSuccess()) for (Database.Error e : r.getErrors()) s += ' ' + e.getStatusCode() + ' ' + clean(e.getMessage()) + ' ' + e.getFields() + ';'; }
                } catch (DmlException e) { s = ' THROWN ' + clean(e.getMessage()) + ' ' + e.getNumDml() + ' ' + e.getDmlIndex(0) + ' ' + e.getDmlType(0) + ' ' + e.getDmlFieldNames(0); }
                s += ' |'; for (L2PfParent__c p : [SELECT Name, Sum__c, Mark__c FROM L2PfParent__c ORDER BY Name]) s += ' ' + p.Name + ' ' + p.Sum__c + ' ' + p.Mark__c;
                s += ' :'; for (L2PfRow__c r : [SELECT Name, Amount__c FROM L2PfRow__c ORDER BY Name]) s += ' ' + r.Name + '=' + r.Amount__c;
                out.add((all ? 'all ' : 'part ') + op + '=' + s + ' logs ' + [SELECT COUNT() FROM L2PfLog__c]);
                Database.rollback(start);
            }
        }
        System.assert(false, String.join(out, '\n'));
    }
    @IsTest static void createFails() { go('create'); }
    @IsTest static void markRefused() { go('rule'); }
    @IsTest static void markSaves() { go('mark'); }
}

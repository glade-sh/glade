@IsTest
private class L2FcTest {
    static List<String> out = new List<String>();
    @TestSetup static void access() {
        User me = new User(Id = UserInfo.getUserId());
        System.runAs(me) { insert new PermissionSetAssignment(AssigneeId = me.Id, PermissionSetId = [SELECT Id FROM PermissionSet WHERE Name = 'L2Fc'].Id); }
    }
    static L2FcA__c p, q; static L2FcB__c o;
    static SObject row(String kind, String name, Integer amount) {
        SObject r = Schema.getGlobalDescribe().get('L2Fc' + kind + '__c').newSObject();
        r.put('Name', name); r.put('Amount__c', amount); r.put('A__c', p.Id); r.put('B__c', o.Id);
        return r;
    }
    static void go(String kind, List<String> ops) {
        System.runAs(new User(Id = UserInfo.getUserId())) {
            for (String op : ops) {
                L2FcLog.off = true; L2FcLog.change = false; L2FcLog.kind = kind;
                p = new L2FcA__c(Name = 'p', Limit__c = 20); insert p; q = new L2FcA__c(Name = 'q', Limit__c = 30); insert q; o = new L2FcB__c(Name = 'o'); insert o;
                SObject a = row(kind, 'a', 4), b = row(kind, 'b', 6), c = row(kind, 'c', 5); c.put('A__c', q.Id);
                if (!op.startsWith('first')) insert a;
                if (!op.startsWith('first') && !op.startsWith('last')) { insert b; insert c; }
                if (op == 'undelete' || op == 'lastUndelete') delete a;
                if (op == 'undeleteA') delete p;
                if (op == 'undeleteB') delete o;
                L2FcLog.events = new List<String>(); L2FcLog.off = false;
                SObject x = a.getSObjectType().newSObject(a.Id);
                if (op == 'first') insert row(kind, 'n', 7);
                if (op == 'firstUpsert') { SObject n = row(kind, 'n', 7); upsert n; }
                if (op == 'firstNull') insert row(kind, 'n', null);
                if (op == 'last') delete x;
                if (op == 'lastUndelete' || op == 'undelete') undelete x;
                if (op == 'more') insert row(kind, 'n', 7);
                if (op == 'change' || op == 'changeInTrigger') { L2FcLog.change = op != 'change'; x.put('Amount__c', 8); update x; }
                if (op == 'deleteA') delete p;
                if (op == 'undeleteA') undelete p;
                if (op == 'deleteB') delete o;
                if (op == 'undeleteB') undelete o;
                if (op == 'deleteTwo') delete new List<L2FcA__c>{p, q};
                L2FcLog.off = true;
                out.add(op + ' =' + String.join(L2FcLog.events, ', '));
            }
        }
        System.assert(false, String.join(out, '\n'));
    }
    @IsTest static void firstQ() { go('Q', new List<String>{'first', 'firstUpsert', 'firstNull'}); }
    @IsTest static void lastQ() { go('Q', new List<String>{'last', 'lastUndelete'}); }
    @IsTest static void moreQ() { go('Q', new List<String>{'more', 'change'}); }
    @IsTest static void deleteAQ() { go('Q', new List<String>{'deleteA', 'undeleteA'}); }
    @IsTest static void deleteBQ() { go('Q', new List<String>{'deleteB', 'undeleteB'}); }
    @IsTest static void deleteTwoQ() { go('Q', new List<String>{'deleteTwo'}); }
    @IsTest static void firstV() { go('V', new List<String>{'first', 'firstUpsert', 'firstNull'}); }
    @IsTest static void lastV() { go('V', new List<String>{'last', 'lastUndelete'}); }
    @IsTest static void moreV() { go('V', new List<String>{'more', 'change'}); }
    @IsTest static void deleteAV() { go('V', new List<String>{'deleteA', 'undeleteA'}); }
    @IsTest static void deleteBV() { go('V', new List<String>{'deleteB', 'undeleteB'}); }
    @IsTest static void deleteTwoV() { go('V', new List<String>{'deleteTwo'}); }
    @IsTest static void triggerV() { go('V', new List<String>{'more', 'changeInTrigger', 'undelete'}); }
}

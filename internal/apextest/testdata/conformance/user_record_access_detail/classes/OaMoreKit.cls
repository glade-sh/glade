@IsTest public class OaMoreKit {
    static User person(String setName) { User u; System.runAs(new User(Id = UserInfo.getUserId())) { u = OaKit.person(setName, null); } return u; }
    static String line(Map<String, Id> made, User u) {
        Map<Id, String> asked = OaKit.direct(made.values(), u.Id), self;
        System.runAs(u) { self = OaKit.direct(made.values(), u.Id); }
        List<String> out = new List<String>();
        for (String way : made.keySet()) { String a = asked.get(made.get(way)), b = self.get(made.get(way)); out.add(way + '=' + a + (a == b ? '' : ' self:' + b)); }
        return 'OA|' + String.join(out, ' ');
    }
    // The user creates the detail, then the share of the master ends or changes.
    public static String creator(String detail, String master) {
        User u = person('OaFull');
        Map<String, Id> made = new Map<String, Id>();
        for (String after : new List<String>{'edit', 'read', 'none'}) {
            if (after == 'read' && master == 'OaRead__c') continue;
            SObject m = Schema.getGlobalDescribe().get(master).newSObject(); m.put('Name', after); insert m;
            SObject s = Schema.getGlobalDescribe().get(master.replace('__c', '__Share')).newSObject();
            s.put('ParentId', m.Id); s.put('UserOrGroupId', u.Id); s.put('AccessLevel', 'Edit'); insert s;
            SObject d = Schema.getGlobalDescribe().get(detail).newSObject(); d.put('Name', after); d.put('M1__c', m.Id);
            System.runAs(u) { insert d; }
            if (after == 'read') { SObject c = s.getSObjectType().newSObject(s.Id); c.put('AccessLevel', 'Read'); update c; }
            if (after == 'none') delete s;
            made.put(after, d.Id);
        }
        return line(made, u);
    }
    public static String account(String detail) {
        User u = person('OaAccount');
        Map<String, Id> made = new Map<String, Id>();
        for (String way : new List<String>{'own', 'none', 'read', 'edit'}) {
            Account m = new Account(Name = way); if (way == 'own') m.OwnerId = u.Id; insert m;
            if (way == 'read' || way == 'edit') insert new AccountShare(AccountId = m.Id, UserOrGroupId = u.Id, AccountAccessLevel = way == 'read' ? 'Read' : 'Edit', OpportunityAccessLevel = 'None');
            SObject d = Schema.getGlobalDescribe().get(detail).newSObject(); d.put('Name', way); d.put('M1__c', m.Id); insert d;
            made.put(way, d.Id);
        }
        return line(made, u);
    }
}

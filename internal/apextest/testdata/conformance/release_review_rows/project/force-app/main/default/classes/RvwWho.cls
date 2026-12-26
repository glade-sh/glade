public class RvwWho {
    public static String who(Id u, Id a) {
        Id me = UserInfo.getUserId();
        return me == u ? 'U' : (me == a ? 'CREATOR' : 'OTHER:' + UserInfo.getUserType());
    }
    public static User make(String tag) {
        Id p = [SELECT Id FROM Profile WHERE Name = 'Standard User'].Id;
        String k = tag + String.valueOf(System.currentTimeMillis()) + String.valueOf(Math.round(Math.random() * 100000));
        return new User(Alias = 'rvw' + tag, Email = 'rvw@example.com', EmailEncodingKey = 'UTF-8', LastName = 'Rvw' + tag,
            LanguageLocaleKey = 'en_US', LocaleSidKey = 'en_US', ProfileId = p, TimeZoneSidKey = 'America/Los_Angeles',
            Username = 'rvw' + k + '@example.com');
    }
    public static User setup() {
        User u = make('u');
        User v = make('v');
        System.runAs(new User(Id = UserInfo.getUserId())) {
            insert new List<User>{ u, v };
            Id ps = [SELECT Id FROM PermissionSet WHERE Name = 'RvwAccess'].Id;
            insert new List<PermissionSetAssignment>{ new PermissionSetAssignment(AssigneeId = u.Id, PermissionSetId = ps), new PermissionSetAssignment(AssigneeId = v.Id, PermissionSetId = ps) };
        }
        insert new List<RvwNote__c>{ new RvwNote__c(Name = 'own', Info__c = 'ofU', OwnerId = u.Id), new RvwNote__c(Name = 'own', Info__c = 'ofV', OwnerId = v.Id), new RvwNote__c(Name = 'own', Info__c = 'ofCreator') };
        return u;
    }
}

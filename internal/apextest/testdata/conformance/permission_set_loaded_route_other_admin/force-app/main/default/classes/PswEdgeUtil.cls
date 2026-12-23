public class PswEdgeUtil {
    public static Boolean armed = false;
    public static String trig;
    public static SObject loadedAssignment() {
        SObject a = PermissionSetAssignment.SObjectType.newSObject(null, true);
        a.put('AssigneeId', UserInfo.getUserId());
        return a;
    }
    public static String both(String tag) {
        return 'psg=' + PswUtil.thrown(new List<SObject>{PswUtil.loadedGroup(tag)}) + '|psa=' + PswUtil.thrown(new List<SObject>{loadedAssignment()});
    }
    public static String fire() {
        armed = true;
        update new User(Id = UserInfo.getUserId(), Title = 'PswEdge');
        return trig;
    }
    public static User admin(String tag) {
        Profile p = [SELECT Id FROM Profile WHERE Name = 'System Administrator' LIMIT 1];
        User u = new User(Alias = 'pswedge', Email = 'psw.edge@example.com', EmailEncodingKey = 'UTF-8', LastName = 'PswEdge',
            LanguageLocaleKey = 'en_US', LocaleSidKey = 'en_US', ProfileId = p.Id, TimeZoneSidKey = 'America/Los_Angeles',
            UserName = 'psw.edge.' + tag + '.' + String.valueOf(Datetime.now().getTime()) + '@example.com');
        insert u;
        return u;
    }
}

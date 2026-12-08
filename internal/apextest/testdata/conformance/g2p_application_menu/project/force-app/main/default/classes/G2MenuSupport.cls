@IsTest public class G2MenuSupport {
    public static User subject(String profileName) {
        String key = 'g2menu' + String.valueOf(Crypto.getRandomLong()) + '@example.invalid';
        Profile p = [SELECT Id FROM Profile WHERE Name = :profileName WITH SYSTEM_MODE LIMIT 1];
        User u = new User(ProfileId=p.Id, Username=key, Email=key, Alias='g2menu', LastName='Menu',
            TimeZoneSidKey='America/Los_Angeles', LocaleSidKey='en_US', EmailEncodingKey='UTF-8', LanguageLocaleKey='en_US');
        insert as system u;
        return u;
    }
    public static Id perm() {
        return [SELECT Id FROM PermissionSet WHERE Name='G2MenuGrant' WITH SYSTEM_MODE LIMIT 1].Id;
    }
    public static void grant(User u) {
        insert as system new PermissionSetAssignment(AssigneeId=u.Id, PermissionSetId=perm());
    }
    public static String names(List<SObject> items) {
        List<String> seen=new List<String>();
        for (SObject item : items) {
            String name=(String)item.get('Name');
            if(name=='G2MenuAlpha' || name=='G2MenuBeta') seen.add(name);
        }
        seen.sort();
        return seen.isEmpty() ? '-' : String.join(seen,',');
    }
}

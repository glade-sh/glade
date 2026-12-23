public class WxSeed {
    static Integer seq = 0;
    public static List<Id> leadIds = new List<Id>();
    static Id profileId(String n) { return [SELECT Id FROM Profile WHERE Name = :n LIMIT 1].Id; }
    static User newUser(String alias, Id pid, Id rid, Id cid) {
        seq++;
        return new User(Alias = alias, Email = alias + '@example.com', EmailEncodingKey = 'UTF-8', LastName = alias,
            LanguageLocaleKey = 'en_US', LocaleSidKey = 'en_US', TimeZoneSidKey = 'America/Los_Angeles',
            ProfileId = pid, UserRoleId = rid, ContactId = cid, UserName = alias + seq + '.' + Math.abs(Crypto.getRandomInteger()) + '@example.com');
    }
    // Seeds an account, contact and nLeads Leads as an administrator, then
    // returns a portal user with the named profile.
    public static User portalUser(String profileName, Integer nLeads) {
        UserRole r = new UserRole(Name = 'Wx Owner Role');
        insert r;
        User owner = newUser('wxown', profileId('System Administrator'), r.Id, null);
        insert owner;
        Contact con;
        leadIds = new List<Id>();
        System.runAs(owner) {
            Account acct = new Account(Name = 'WxAcct'); insert acct;
            con = new Contact(LastName = 'WxCon', AccountId = acct.Id); insert con;
            List<Lead> leads = new List<Lead>();
            for (Integer i = 0; i < nLeads; i++) leads.add(new Lead(LastName = 'WxLead' + i, Company = 'WxCo'));
            insert leads;
            for (Lead l : leads) leadIds.add(l.Id);
        }
        User u = newUser('wxprt', profileId(profileName), null, con.Id);
        insert u;
        return u;
    }
    public static String cnt(String q) {
        try { return String.valueOf(Database.countQuery(q)); } catch (Exception e) { return 'E'; }
    }
    public static String byId(Id lid) { return cnt('SELECT count() FROM Lead WHERE Id = \'' + lid + '\''); }
    public static String all() { return cnt('SELECT count() FROM Lead'); }
}

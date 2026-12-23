public class QsCountSupport {
    static Integer seq = 0;
    static Id profileId(String n) { return [SELECT Id FROM Profile WHERE Name = :n LIMIT 1].Id; }
    static User newUser(String alias, Id pid, Id rid, Id cid) {
        seq++;
        return new User(Alias = alias, Email = alias + '@example.com', EmailEncodingKey = 'UTF-8', LastName = alias,
            LanguageLocaleKey = 'en_US', LocaleSidKey = 'en_US', TimeZoneSidKey = 'America/Los_Angeles',
            ProfileId = pid, UserRoleId = rid, ContactId = cid, UserName = alias + seq + '.' + Math.abs(Crypto.getRandomInteger()) + '@example.com');
    }
    static String cnt(String q) {
        try { return String.valueOf(Database.countQuery(q)); } catch (Exception e) { return 'E'; }
    }
    public static void observe(String tag, String profileName) {
        UserRole r = new UserRole(Name = 'Qs Owner Role');
        insert r;
        User owner = newUser('qsown', profileId('System Administrator'), r.Id, null);
        insert owner;
        Case other; Case own; Lead ld; Contact con;
        System.runAs(owner) {
            Account acct = new Account(Name = 'QsAcct'); insert acct;
            con = new Contact(LastName = 'QsCon', AccountId = acct.Id); insert con;
            other = new Case(Subject = 'QsOther'); insert other;
            own = new Case(Subject = 'QsOwn', ContactId = con.Id, AccountId = acct.Id); insert own;
            ld = new Lead(LastName = 'QsLead', Company = 'QsCo'); insert ld;
        }
        User u = newUser('qsprt', profileId(profileName), null, con.Id);
        insert u;
        String m = tag;
        System.runAs(u) {
            m += '|q=' + cnt('SELECT count() FROM Case WHERE Id = \'' + other.Id + '\'')
                + ',' + cnt('SELECT count() FROM Case WHERE Id = \'' + own.Id + '\'')
                + ',' + cnt('SELECT count() FROM Lead WHERE Id = \'' + ld.Id + '\'')
                + '|all=' + cnt('SELECT count() FROM Lead');
        }
        System.assert(false, m);
    }
}

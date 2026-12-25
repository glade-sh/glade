public class PlfSetControllerClear {
    public static String run() { List<String> t = new List<String>(); insert new Account(Name = 'a'); List<Account> given = [SELECT Id, Name FROM Account]; ApexPages.StandardSetController c = new ApexPages.StandardSetController(given); List<SObject> got = c.getRecords(); got.clear(); t.add('afterClear=' + (c.getRecords().size())); return String.join(t, ' '); }
}

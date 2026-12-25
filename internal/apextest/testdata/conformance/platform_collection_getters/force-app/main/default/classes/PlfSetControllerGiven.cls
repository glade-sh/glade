public class PlfSetControllerGiven {
    public static String run() { List<String> t = new List<String>(); insert new Account(Name = 'a'); List<Account> given = [SELECT Id, Name FROM Account]; ApexPages.StandardSetController c = new ApexPages.StandardSetController(given); List<SObject> got = c.getRecords(); given.add(new Account(Name = 'c')); t.add('records=' + (c.getRecords().size())); t.add('given=' + (given.size())); return String.join(t, ' '); }
}

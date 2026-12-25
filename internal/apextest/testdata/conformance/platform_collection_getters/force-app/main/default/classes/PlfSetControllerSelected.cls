public class PlfSetControllerSelected {
    public static String run() { List<String> t = new List<String>(); insert new Account(Name = 'a'); List<Account> given = [SELECT Id, Name FROM Account]; ApexPages.StandardSetController c = new ApexPages.StandardSetController(given); List<SObject> got = c.getRecords(); List<Account> chosen = new List<Account>{ given[0] }; c.setSelected(chosen); chosen.add(new Account(Name = 'c')); t.add('selected=' + (c.getSelected().size())); return String.join(t, ' '); }
}

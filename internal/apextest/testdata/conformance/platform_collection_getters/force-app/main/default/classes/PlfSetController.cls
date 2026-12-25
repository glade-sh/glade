public class PlfSetController {
    public static String run() { List<String> t = new List<String>(); insert new Account(Name = 'a'); List<Account> given = [SELECT Id, Name FROM Account]; ApexPages.StandardSetController c = new ApexPages.StandardSetController(given); List<SObject> got = c.getRecords(); t.add('sameGiven=' + ((Object) got === (Object) given)); t.add('sameRow=' + ((Object) got[0] === (Object) given[0])); given[0].Name = 'b'; t.add('rowName=' + (got[0].get('Name'))); return String.join(t, ' '); }
}

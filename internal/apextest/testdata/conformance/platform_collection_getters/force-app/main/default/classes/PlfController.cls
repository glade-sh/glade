public class PlfController {
    public static String run() { List<String> t = new List<String>(); Account a = new Account(Name = 'a'); ApexPages.StandardController c = new ApexPages.StandardController(a); a.Phone = '1'; t.add('live=' + (((Account) c.getRecord()).Phone)); t.add('same=' + ((Object) c.getRecord() === (Object) a)); return String.join(t, ' '); }
}

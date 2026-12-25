public class HolRecordsWider {
    public static String run() { List<Account> a = new List<Account>{ new Account() }; List<SObject> b = a; b.add(new Contact()); return a.size() + ' ' + b.size(); }
}

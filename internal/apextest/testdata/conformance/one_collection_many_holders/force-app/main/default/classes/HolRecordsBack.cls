public class HolRecordsBack {
    public static String run() { List<SObject> a = new List<SObject>{ new Account() }; List<Account> b = (List<Account>) a; b.add(new Account()); return a.size() + ' ' + b.size(); }
}

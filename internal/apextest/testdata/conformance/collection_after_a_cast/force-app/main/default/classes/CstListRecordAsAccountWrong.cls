public class CstListRecordAsAccountWrong {
    public static String run() { List<SObject> a = new List<SObject>{ new Contact() }; Object o = a; List<Account> b = (List<Account>) o; b.add(new Account()); return a.size() + ' ' + b.size() + ' same ' + (o === (Object) b); }
}

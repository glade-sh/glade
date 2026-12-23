public class SnInOwn {
    public class Account { public String foo; }
    void run() {
        Object o;
        Account a = new Account();
        o = a.foo;
        o = a.Name;
        o = a?.Name;
        a.none();
        List<Account> l = new List<Account>{ a };
        o = l[0].Name;
        l[0].none();
    }
}

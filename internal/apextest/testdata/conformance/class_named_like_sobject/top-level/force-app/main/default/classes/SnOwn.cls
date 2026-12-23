public class SnOwn {
    void run() {
        Account a = new Account();
        a.foo = 'x';
        a.run();
        Object o = a?.foo;
        List<Account> l = new List<Account>{ a };
        o = l[0].foo;
    }
}

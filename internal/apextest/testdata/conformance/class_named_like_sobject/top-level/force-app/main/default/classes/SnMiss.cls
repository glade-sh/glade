public class SnMiss {
    void run() {
        Object o;
        Account a = new Account();
        o = a.Name;
        o = a?.Name;
        o = a.get('Name');
        a.none();
        List<Account> l = new List<Account>{ a };
        o = l[0].Name;
        o = new Account().Name;
        o = ((Account) o).Name;
        l[0].none();
    }
}

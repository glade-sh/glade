public class BatDirect {
    public static String came = '';
    public void account(List<Account> scope) { came += 'account; '; }
    public void run(List<Account> scope) { came += 'account; '; }
    public void run(List<SObject> scope) { came += 'sobject; '; }
    public static String calls() {
        BatDirect d = new BatDirect(); List<Account> accounts = new List<Account>{ new Account() }; List<SObject> rows = accounts; List<SObject> plain = new List<SObject>{ new Contact() }; Object o = accounts;
        d.run(accounts); d.run(rows); d.run(plain); d.run((List<SObject>) o);
        return came;
    }
}

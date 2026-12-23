public class SrBadClass {
    void f(Schema.Contact c, List<Schema.Contact> xs) {
        Account a = c.Account;
        String s = c.Account.Owner;
        Account.Nm n = xs[0].Account.Phone;
    }
}

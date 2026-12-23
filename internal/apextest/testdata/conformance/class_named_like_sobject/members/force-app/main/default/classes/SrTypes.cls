public class SrTypes {
    void f(Schema.Contact c, List<Schema.Contact> xs) {
        Schema.User u = c.Account.Owner;
        u = xs[0].Account.Owner;
        String p = xs[0].Account.Phone;
        p = c.Account?.Phone;
        List<Schema.Contact> l = xs[0].Account.Contacts;
        Schema.Account a = c.Account;
        a = xs[0].Account;
    }
}

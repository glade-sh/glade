public class SrChild {
    void f(Schema.Contact c, List<Schema.Contact> xs) {
        Object o = xs[0].Account.Contacts[0].LastName;
        o = c.Account.Contacts.get(0).LastName;
        o = c.Account?.Contacts?.size();
        for (Schema.Contact x : c.Account.Contacts) { o = x.LastName; }
    }
}

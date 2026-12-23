public class SpRead {
    void f(Schema.Contact c, List<Schema.Contact> xs) {
        Object o = c.Account.Name;
        o = c.Account?.Name;
        o = xs[0].Account.Name;
        o = xs.get(0).Account.Phone;
        o = xs[0].Account.Owner.Name;
        o = c.Account.Owner?.Name;
    }
}

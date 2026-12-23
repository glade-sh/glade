public class SfRead {
    void f(Schema.Contact c, List<Schema.Contact> xs) {
        Object o = c.Account.Name;
        o = xs[0].Account.Name;
        o = xs[0].Account.Site;
    }
}

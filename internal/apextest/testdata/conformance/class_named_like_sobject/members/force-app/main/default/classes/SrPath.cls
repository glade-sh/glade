public class SrPath {
    void f(Schema.Contact c, List<Schema.Contact> xs) {
        Object o = c.Account.Owner.Name;
        o = c.Account?.Owner?.Name;
        o = c.Account.Owner?.Name;
        o = xs[0].Account.Owner.Name;
        o = xs.get(0).Account.Owner.Name;
        o = [SELECT Account.Owner.Name FROM Contact][0].Account.Owner.Name;
        o = [SELECT Account.Owner.Name FROM Contact].Account?.Owner?.Name;
        o = ((Schema.Contact) c).Account.Owner.Name;
    }
}

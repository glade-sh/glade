public class SrCall {
    void f(Schema.Contact c, List<Schema.Contact> xs) {
        Object o = xs[0].Account.Owner.get('Name');
        o = c.Account.Owner.get('Name');
        o = c.Account.Owner?.getSObjectType();
        o = c.Account.Phone.length();
        o = xs[0].Account.Phone.length();
        o = xs[0].Account.Name.length();
    }
}

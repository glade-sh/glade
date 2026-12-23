public class SnCall {
    void run(Schema.Contact c, Schema.Account a, List<Schema.Contact> xs, Schema.User u) {
        Object o;
        o = c.Account.get('Name');
        o = c.Account?.get('Name');
        o = c.Account.getSObjectType();
        o = c.Account.getPopulatedFieldsAsMap();
        o = xs[0].Account.get('Name');
        a.Contacts[0].put('LastName', 'x');
        a.Contacts.get(0).put('LastName', 'x');
        o = a.Contacts[0].isSet('LastName');
        o = u.Profile.get('Name');
        o = u.UserRole.get('Name');
    }
}

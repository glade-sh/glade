public class SnInClass {
    public class Account { public String foo; }
    public class UserRole {}
    void run(Contact c, List<Contact> xs, User u, SObject x) {
        Object o;
        o = c.Account?.Name;
        o = c?.Account.Name;
        o = xs[0].Account.Name;
        o = xs.get(0).Account.Name;
        o = ((Contact) x).Account.Name;
        o = c.Account.get('Name');
        o = c.Account.getSObjectType();
        o = u.UserRole?.Name;
        o = u.UserRole.get('Name');
        o = [SELECT Account.Name FROM Contact][0].Account.Name;
    }
}

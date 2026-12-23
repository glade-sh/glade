public class SnChild {
    void run(Schema.Account a, List<Schema.Account> xs) {
        Object o;
        o = a.Contacts[0].LastName;
        o = a.Contacts[0]?.LastName;
        o = a.Contacts.get(0).LastName;
        o = a.Contacts.get(0).Account?.Name;
        o = xs[0].Contacts[0].LastName;
        a.Contacts[0].LastName = 'x';
        for (Schema.Contact c : a.Contacts) {
            o = c.LastName;
        }
    }
}

public class ChgOther {
    public static void change(Account a) {
        a.Contacts[0] = Chg.x();
        a.Contacts[1].LastName = 'y';
        a.Contacts.remove(2);
    }
    public static void changeRows(List<Contact> rows) {
        rows[0] = Chg.x();
        rows[1].LastName = 'y';
        rows.remove(2);
    }
    public static String inJson(Account a) {
        String out = '';
        Map<String, Object> all = (Map<String, Object>) JSON.deserializeUntyped(JSON.serialize(a));
        for (Object o : (List<Object>) ((Map<String, Object>) all.get('Contacts')).get('records')) {
            out += ((Map<String, Object>) o).get('LastName');
        }
        return out;
    }
    public static String stored(Account a) {
        return Chg.names([SELECT Id, LastName FROM Contact WHERE AccountId = :a.Id ORDER BY LastName DESC]);
    }
}

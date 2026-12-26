// A list of records that is held as an Object or as a list: can it be cast to one record?
public class ChcRun {
    public static Account stored(Integer contacts) {
        Account parent = new Account(Name = 'parent');
        insert parent;
        List<Contact> children = new List<Contact>();
        for (Integer i = 0; i < contacts; i++) {
            children.add(new Contact(LastName = 'c' + i, AccountId = parent.Id));
        }
        insert children;
        return [SELECT Id, (SELECT Id, LastName FROM Contacts ORDER BY LastName) FROM Account WHERE Id = :parent.Id];
    }
    public static String cast1(Object held) {
        if (held == null) {
            return 'null';
        }
        String size = held instanceof List<SObject> ? 'size ' + ((List<SObject>) held).size() + ' ' : 'no list ';
        try {
            SObject row = (SObject) held;
            size += 'cast ' + (row == null ? 'null' : String.valueOf(row.get('LastName')));
        } catch (Exception e) {
            size += e.getTypeName() + ' ' + e.getMessage();
        }
        try {
            Contact row = (Contact) held;
            size += ', Contact ' + (row == null ? 'null' : row.LastName);
        } catch (Exception e) {
            size += ', Contact ' + e.getTypeName() + ' ' + e.getMessage();
        }
        return size + ', is SObject ' + (held instanceof SObject) + ', is Contact ' + (held instanceof Contact);
    }
    public static String change(Integer contacts, String how) {
        Account a = stored(contacts);
        Map<String, Object> m = a.getPopulatedFieldsAsMap();
        Object fromMap = m.get('Contacts');
        Object fromRecord = a.getSObjects('Contacts');
        Object fromField = a.Contacts;
        if (how == 'remove map') {
            ((List<SObject>) m.get('Contacts')).remove(0);
        } else if (how == 'remove record') {
            a.getSObjects('Contacts').remove(0);
        } else if (how == 'remove fromMap') {
            ((List<SObject>) fromMap).remove(0);
        } else if (how == 'remove fromRecord') {
            ((List<SObject>) fromRecord).remove(0);
        } else if (how == 'remove field') {
            a.Contacts.remove(0);
        } else if (how == 'add map') {
            ((List<SObject>) fromMap).add(new Contact(LastName = 'new'));
        } else if (how == 'add record') {
            a.getSObjects('Contacts').add(new Contact(LastName = 'new'));
        } else if (how == 'clear') {
            a.getSObjects('Contacts').clear();
        }
        String rows = 'ROWS\none list: ' + (fromMap === fromRecord) + ' ' + (m.get('Contacts') === a.getSObjects('Contacts')) + ' ' + (fromField === fromRecord);
        Map<String, Object> holders = new Map<String, Object>{ 'map read again' => m.get('Contacts'), 'record read again' => a.getSObjects('Contacts'), 'fromMap' => fromMap, 'fromRecord' => fromRecord, 'fromField' => fromField,
            'new map' => a.getPopulatedFieldsAsMap().get('Contacts') };
        for (String name : new List<String>{ 'map read again', 'record read again', 'fromMap', 'fromRecord', 'fromField', 'new map' }) {
            rows += '\n' + name + ': ' + cast1(holders.get(name));
        }
        return rows;
    }
}

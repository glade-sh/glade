public without sharing class NbG3P30CountVERSIONWork {
    public static void seed() {
        insert new List<Account>{new Account(Name='Nacre Orchard A'), new Account(Name='Nacre Orchard B'),
            new Account(Name='Nacre Orchard C')};
    }

    public static Database.PaginationCursor open() {
        return Database.getPaginationCursor('SELECT Id, Name FROM Account WHERE Name LIKE \'Nacre Orchard%\' ORDER BY Name');
    }

    public static List<String> names(Object value, String field) {
        List<String> names = new List<String>();
        for (SObject record : ((Database.CursorFetchResult)value).getRecords()) {
            names.add(String.valueOf(record.get(field)));
        }
        return names;
    }

    public static List<String> allNames(Object value, String field) {
        Database.PaginationCursor cursor = (Database.PaginationCursor)value;
        Integer size = cursor.getNumRecords();
        return size == 0 ? new List<String>() : names(cursor.fetchPage(0, size), field);
    }
}

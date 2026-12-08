public without sharing class NbG3P33ScopeVERSIONWork {
    public static void seed() {
        insert new List<Account>{new Account(Name='Nacre Orchard A'), new Account(Name='Nacre Orchard B'),
            new Account(Name='Nacre Orchard C')};
    }

    public static List<String> names(Object value, String field) {
        List<String> names = new List<String>();
        for (SObject record : ((Database.CursorFetchResult)value).getRecords()) {
            names.add(String.valueOf(record.get(field)));
        }
        return names;
    }

    public static String offsets(Object value) {
        Database.PaginationCursor cursor = (Database.PaginationCursor)value;
        Integer size = cursor.getNumRecords();
        String first = size == 0 ? '[]' : JSON.serialize(names(cursor.fetchPage(0, 1), 'Name'));
        String second = size < 2 ? '[]' : JSON.serialize(names(cursor.fetchPage(1, 1), 'Name'));
        return 'count=' + size + ';first=' + first + ';offset=' + second;
    }
}

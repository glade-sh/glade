public without sharing class NbG3P29CursorCountVERSIONWork {
    public static void seed() {
        insert new List<Account>{new Account(Name='Nacre Orchard A'), new Account(Name='Nacre Orchard B'),
            new Account(Name='Nacre Orchard C')};
    }

    public static Database.PaginationCursor open() {
        return Database.getPaginationCursor('SELECT Id, Name FROM Account WHERE Name LIKE \'Nacre Orchard%\' ORDER BY Name');
    }

    public static void readTwoPages(Object value) {
        Database.PaginationCursor cursor = (Database.PaginationCursor)value;
        cursor.fetchPage(0, 1);
        cursor.fetchPage(1, 2);
    }
}

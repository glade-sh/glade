public without sharing class NbG3P27DeletedRecordsVERSIONWork {
    public static void seed() {
        insert new List<Account>{new Account(Name='Nacre Orchard A'), new Account(Name='Nacre Orchard B'),
            new Account(Name='Nacre Orchard C')};
    }

    public static Database.PaginationCursor open() {
        return Database.getPaginationCursor('SELECT Id, Name FROM Account WHERE Name LIKE \'Nacre Orchard%\' ORDER BY Name');
    }

    public static Database.CursorFetchResult page() {
        return open().fetchPage(1, 1);
    }
}

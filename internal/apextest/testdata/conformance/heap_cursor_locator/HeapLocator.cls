@IsTest
private class HeapLocator {
    @IsTest static void emptyCase() {
        insert new List<Account>{new Account(Name='a')};
        Integer before = Limits.getHeapSize();

        Integer h1 = Limits.getHeapSize();

        Integer h2 = Limits.getHeapSize();

        Integer after = Limits.getHeapSize();
        System.assert(false, 'H|' + before + '|' + h1 + '|' + h2 + '|' + after);
    }

    @IsTest static void iterator1() {
        insert new List<Account>{new Account(Name='a')};
        Integer before = Limits.getHeapSize();
        Database.QueryLocatorIterator it = Database.getQueryLocator('SELECT Id FROM Account').iterator();
        Integer h1 = Limits.getHeapSize();
        SObject obj = it.next();
        Integer h2 = Limits.getHeapSize();
        it = null;
        Integer after = Limits.getHeapSize();
        System.assert(false, 'H|' + before + '|' + h1 + '|' + h2 + '|' + after);
    }

    @IsTest static void iterator3() {
        insert new List<Account>{new Account(Name='a'), new Account(Name='b'), new Account(Name='c')};
        Integer before = Limits.getHeapSize();
        Database.QueryLocatorIterator it = Database.getQueryLocator('SELECT Id FROM Account').iterator();
        Integer h1 = Limits.getHeapSize();
        SObject obj = it.next();
        Integer h2 = Limits.getHeapSize();
        it = null;
        Integer after = Limits.getHeapSize();
        System.assert(false, 'H|' + before + '|' + h1 + '|' + h2 + '|' + after);
    }

    @IsTest static void passCheck() {
        Integer before = Limits.getHeapSize();
        Integer after = Limits.getHeapSize();
        System.assert(before > 0 && after > 0);






    }
}

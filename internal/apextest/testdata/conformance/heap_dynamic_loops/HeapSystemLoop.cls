@IsTest
private class HeapSystemLoop {
    @IsTest static void emptyCaseX() {
        insert new List<Account>{new Account(Name='a'), new Account(Name='b'), new Account(Name='c')}; String q = 'SELECT Id FROM Account';
        Integer before = Limits.getHeapSize();

        Integer h1 = Limits.getHeapSize();

        Integer after = Limits.getHeapSize();
        System.assert(false, 'H|' + before + '|' + h1 + '|' + after);
    }

    @IsTest static void systemPair() {
        insert new List<Account>{new Account(Name='a'), new Account(Name='b'), new Account(Name='c')}; String q = 'SELECT Id FROM Account';
        Integer before = Limits.getHeapSize();
        for (Account a : Database.query(q, AccessLevel.SYSTEM_MODE)) {}
        Integer h1 = Limits.getHeapSize();
        for (Account a : Database.query(q, AccessLevel.SYSTEM_MODE)) {}
        Integer after = Limits.getHeapSize();
        System.assert(false, 'H|' + before + '|' + h1 + '|' + after);
    }

    @IsTest static void plainModeX() {
        insert new List<Account>{new Account(Name='a'), new Account(Name='b'), new Account(Name='c')}; String q = 'SELECT Id FROM Account';
        Integer before = Limits.getHeapSize();
        for (Account a : Database.query(q)) {}
        Integer h1 = Limits.getHeapSize();
        for (Account a : Database.query(q, AccessLevel.SYSTEM_MODE)) {}
        Integer after = Limits.getHeapSize();
        System.assert(false, 'H|' + before + '|' + h1 + '|' + after);
    }

    @IsTest static void modePlainX() {
        insert new List<Account>{new Account(Name='a'), new Account(Name='b'), new Account(Name='c')}; String q = 'SELECT Id FROM Account';
        Integer before = Limits.getHeapSize();
        for (Account a : Database.query(q, AccessLevel.SYSTEM_MODE)) {}
        Integer h1 = Limits.getHeapSize();
        for (Account a : Database.query(q)) {}
        Integer after = Limits.getHeapSize();
        System.assert(false, 'H|' + before + '|' + h1 + '|' + after);
    }

    @IsTest static void passCheckX() {
        Integer before = Limits.getHeapSize();
        Integer after = Limits.getHeapSize();
        System.assert(before > 0 && after > 0);




    }
}

@IsTest
private class HeapCursor {
    @IsTest static void emptyCaseXX() {
        insert new List<Account>{new Account(Name='a')};
        Integer before = Limits.getHeapSize();

        Integer h1 = Limits.getHeapSize();

        Integer h2 = Limits.getHeapSize();

        Integer after = Limits.getHeapSize();
        System.assert(false, 'H|' + before + '|' + h1 + '|' + h2 + '|' + after);
    }

    @IsTest static void dropPage1XX() {
        insert new List<Account>{new Account(Name='a')};
        Integer before = Limits.getHeapSize();
        Database.Cursor c = Database.getCursor('SELECT Id FROM Account');
        Integer h1 = Limits.getHeapSize();
        List<SObject> p = c.fetch(0, 1);
        Integer h2 = Limits.getHeapSize();
        p = null;
        Integer after = Limits.getHeapSize();
        System.assert(false, 'H|' + before + '|' + h1 + '|' + h2 + '|' + after);
    }

    @IsTest static void dropCursor1() {
        insert new List<Account>{new Account(Name='a')};
        Integer before = Limits.getHeapSize();
        Database.Cursor c = Database.getCursor('SELECT Id FROM Account');
        Integer h1 = Limits.getHeapSize();
        List<SObject> p = c.fetch(0, 1);
        Integer h2 = Limits.getHeapSize();
        c = null;
        Integer after = Limits.getHeapSize();
        System.assert(false, 'H|' + before + '|' + h1 + '|' + h2 + '|' + after);
    }

    @IsTest static void dropPage3XX() {
        insert new List<Account>{new Account(Name='a'), new Account(Name='b'), new Account(Name='c')};
        Integer before = Limits.getHeapSize();
        Database.Cursor c = Database.getCursor('SELECT Id FROM Account');
        Integer h1 = Limits.getHeapSize();
        List<SObject> p = c.fetch(0, 1);
        Integer h2 = Limits.getHeapSize();
        p = null;
        Integer after = Limits.getHeapSize();
        System.assert(false, 'H|' + before + '|' + h1 + '|' + h2 + '|' + after);
    }

    @IsTest static void dropCursor3() {
        insert new List<Account>{new Account(Name='a'), new Account(Name='b'), new Account(Name='c')};
        Integer before = Limits.getHeapSize();
        Database.Cursor c = Database.getCursor('SELECT Id FROM Account');
        Integer h1 = Limits.getHeapSize();
        List<SObject> p = c.fetch(0, 1);
        Integer h2 = Limits.getHeapSize();
        c = null;
        Integer after = Limits.getHeapSize();
        System.assert(false, 'H|' + before + '|' + h1 + '|' + h2 + '|' + after);
    }

    @IsTest static void passCheckXX() {
        Integer before = Limits.getHeapSize();
        Integer after = Limits.getHeapSize();
        System.assert(before > 0 && after > 0);






    }
}

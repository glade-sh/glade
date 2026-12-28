@IsTest
private class HeapSavedIds {
    @IsTest static void emptyCase() {
        Account a = new Account(Name='abc'); insert a;
        Integer before = Limits.getHeapSize();

        Integer h1 = Limits.getHeapSize();

        Integer h2 = Limits.getHeapSize();

        Integer h3 = Limits.getHeapSize();

        Integer after = Limits.getHeapSize();
        System.assert(false, 'H|' + before + '|' + h1 + '|' + h2 + '|' + h3 + '|' + after);
    }

    @IsTest static void allReadsX() {
        Account a = new Account(Name='abc'); insert a;
        Integer before = Limits.getHeapSize();
        Id x = a.Id;
        Integer h1 = Limits.getHeapSize();
        Id y = a.Id;
        Integer h2 = Limits.getHeapSize();
        Id z = x;
        Integer h3 = Limits.getHeapSize();
        String s = a.Id;
        Integer after = Limits.getHeapSize();
        System.assert(false, 'H|' + before + '|' + h1 + '|' + h2 + '|' + h3 + '|' + after);
    }

    @IsTest static void directIdX() {
        Account a = new Account(Name='abc'); insert a;
        Integer before = Limits.getHeapSize();
        Id x = a.Id;
        Integer after = Limits.getHeapSize();
        System.assert(false, 'H|' + before + '|' + after);






    }

    @IsTest static void asStringX() {
        Account a = new Account(Name='abc'); insert a;
        Integer before = Limits.getHeapSize();
        String s = a.Id;
        Integer after = Limits.getHeapSize();
        System.assert(false, 'H|' + before + '|' + after);






    }

    @IsTest static void copyIdXXX() {
        Account a = new Account(Name='abc'); insert a;
        Integer before = Limits.getHeapSize();
        Id x = a.Id;
        Integer h1 = Limits.getHeapSize();
        Id z = x;
        Integer after = Limits.getHeapSize();
        System.assert(false, 'H|' + before + '|' + h1 + '|' + after);




    }

    @IsTest static void passCheck() {
        Integer before = Limits.getHeapSize();
        Integer after = Limits.getHeapSize();
        System.assert(before > 0 && after > 0);








    }
}

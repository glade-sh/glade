@IsTest
private class HeapQueryLoops {
    @IsTest static void emptyCaseXX() {
        insert new List<Account>{new Account(Name='a'), new Account(Name='b'), new Account(Name='c')};
        Integer first, last;
        Integer before = Limits.getHeapSize();

        first = Limits.getHeapSize();
        last = Limits.getHeapSize();

        Integer after = Limits.getHeapSize();
        System.assert(false, 'H|' + before + '|' + first + '|' + last + '|' + after);
    }

    @IsTest static void rowsId1XXXX() {
        insert new List<Account>{new Account(Name='a'), new Account(Name='b'), new Account(Name='c')};
        Integer first, last;
        Integer before = Limits.getHeapSize();
        for (Account a : [SELECT Id FROM Account LIMIT 1]) {
            if (first == null) first = Limits.getHeapSize();
            last = Limits.getHeapSize();
        }
        Integer after = Limits.getHeapSize();
        System.assert(false, 'H|' + before + '|' + first + '|' + last + '|' + after);
    }

    @IsTest static void rowsId2XXXX() {
        insert new List<Account>{new Account(Name='a'), new Account(Name='b'), new Account(Name='c')};
        Integer first, last;
        Integer before = Limits.getHeapSize();
        for (Account a : [SELECT Id FROM Account LIMIT 2]) {
            if (first == null) first = Limits.getHeapSize();
            last = Limits.getHeapSize();
        }
        Integer after = Limits.getHeapSize();
        System.assert(false, 'H|' + before + '|' + first + '|' + last + '|' + after);
    }

    @IsTest static void rowsId3XXXX() {
        insert new List<Account>{new Account(Name='a'), new Account(Name='b'), new Account(Name='c')};
        Integer first, last;
        Integer before = Limits.getHeapSize();
        for (Account a : [SELECT Id FROM Account LIMIT 3]) {
            if (first == null) first = Limits.getHeapSize();
            last = Limits.getHeapSize();
        }
        Integer after = Limits.getHeapSize();
        System.assert(false, 'H|' + before + '|' + first + '|' + last + '|' + after);
    }

    @IsTest static void rowsIdName1() {
        insert new List<Account>{new Account(Name='a'), new Account(Name='b'), new Account(Name='c')};
        Integer first, last;
        Integer before = Limits.getHeapSize();
        for (Account a : [SELECT Id, Name FROM Account LIMIT 1]) {
            if (first == null) first = Limits.getHeapSize();
            last = Limits.getHeapSize();
        }
        Integer after = Limits.getHeapSize();
        System.assert(false, 'H|' + before + '|' + first + '|' + last + '|' + after);
    }

    @IsTest static void rowsIdName2() {
        insert new List<Account>{new Account(Name='a'), new Account(Name='b'), new Account(Name='c')};
        Integer first, last;
        Integer before = Limits.getHeapSize();
        for (Account a : [SELECT Id, Name FROM Account LIMIT 2]) {
            if (first == null) first = Limits.getHeapSize();
            last = Limits.getHeapSize();
        }
        Integer after = Limits.getHeapSize();
        System.assert(false, 'H|' + before + '|' + first + '|' + last + '|' + after);
    }

    @IsTest static void rowsIdName3() {
        insert new List<Account>{new Account(Name='a'), new Account(Name='b'), new Account(Name='c')};
        Integer first, last;
        Integer before = Limits.getHeapSize();
        for (Account a : [SELECT Id, Name FROM Account LIMIT 3]) {
            if (first == null) first = Limits.getHeapSize();
            last = Limits.getHeapSize();
        }
        Integer after = Limits.getHeapSize();
        System.assert(false, 'H|' + before + '|' + first + '|' + last + '|' + after);
    }

    @IsTest static void pageId1XXXX() {
        insert new List<Account>{new Account(Name='a'), new Account(Name='b'), new Account(Name='c')};
        Integer first, last;
        Integer before = Limits.getHeapSize();
        for (List<Account> l : [SELECT Id FROM Account LIMIT 1]) {
            if (first == null) first = Limits.getHeapSize();
            last = Limits.getHeapSize();
        }
        Integer after = Limits.getHeapSize();
        System.assert(false, 'H|' + before + '|' + first + '|' + last + '|' + after);
    }

    @IsTest static void pageId2XXXX() {
        insert new List<Account>{new Account(Name='a'), new Account(Name='b'), new Account(Name='c')};
        Integer first, last;
        Integer before = Limits.getHeapSize();
        for (List<Account> l : [SELECT Id FROM Account LIMIT 2]) {
            if (first == null) first = Limits.getHeapSize();
            last = Limits.getHeapSize();
        }
        Integer after = Limits.getHeapSize();
        System.assert(false, 'H|' + before + '|' + first + '|' + last + '|' + after);
    }

    @IsTest static void pageId3XXXX() {
        insert new List<Account>{new Account(Name='a'), new Account(Name='b'), new Account(Name='c')};
        Integer first, last;
        Integer before = Limits.getHeapSize();
        for (List<Account> l : [SELECT Id FROM Account LIMIT 3]) {
            if (first == null) first = Limits.getHeapSize();
            last = Limits.getHeapSize();
        }
        Integer after = Limits.getHeapSize();
        System.assert(false, 'H|' + before + '|' + first + '|' + last + '|' + after);
    }

    @IsTest static void pageIdName1() {
        insert new List<Account>{new Account(Name='a'), new Account(Name='b'), new Account(Name='c')};
        Integer first, last;
        Integer before = Limits.getHeapSize();
        for (List<Account> l : [SELECT Id, Name FROM Account LIMIT 1]) {
            if (first == null) first = Limits.getHeapSize();
            last = Limits.getHeapSize();
        }
        Integer after = Limits.getHeapSize();
        System.assert(false, 'H|' + before + '|' + first + '|' + last + '|' + after);
    }

    @IsTest static void pageIdName2() {
        insert new List<Account>{new Account(Name='a'), new Account(Name='b'), new Account(Name='c')};
        Integer first, last;
        Integer before = Limits.getHeapSize();
        for (List<Account> l : [SELECT Id, Name FROM Account LIMIT 2]) {
            if (first == null) first = Limits.getHeapSize();
            last = Limits.getHeapSize();
        }
        Integer after = Limits.getHeapSize();
        System.assert(false, 'H|' + before + '|' + first + '|' + last + '|' + after);
    }

    @IsTest static void pageIdName3() {
        insert new List<Account>{new Account(Name='a'), new Account(Name='b'), new Account(Name='c')};
        Integer first, last;
        Integer before = Limits.getHeapSize();
        for (List<Account> l : [SELECT Id, Name FROM Account LIMIT 3]) {
            if (first == null) first = Limits.getHeapSize();
            last = Limits.getHeapSize();
        }
        Integer after = Limits.getHeapSize();
        System.assert(false, 'H|' + before + '|' + first + '|' + last + '|' + after);
    }

    @IsTest static void passCheckXX() {
        Integer before = Limits.getHeapSize();
        Integer after = Limits.getHeapSize();
        System.assert(before > 0 && after > 0);






    }
}

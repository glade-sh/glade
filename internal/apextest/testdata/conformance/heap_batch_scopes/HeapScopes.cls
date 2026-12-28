@IsTest
private class HeapScopes {
    @IsTest static void listZeroX() {

        Test.startTest();
        Integer before = Limits.getHeapSize();
        Database.executeBatch(new HeapScopeListZero(), 200);
        Test.stopTest();
        Integer after = Limits.getHeapSize();
        System.assert(false, 'NO_EXECUTE|' + before + '|' + after);
    }

    @IsTest static void listSoloX() {

        Test.startTest();
        Integer before = Limits.getHeapSize();
        Database.executeBatch(new HeapScopeListSolo(), 200);
        Test.stopTest();
        Integer after = Limits.getHeapSize();
        System.assert(false, 'NO_EXECUTE|' + before + '|' + after);
    }

    @IsTest static void listTrioX() {

        Test.startTest();
        Integer before = Limits.getHeapSize();
        Database.executeBatch(new HeapScopeListTrio(), 200);
        Test.stopTest();
        Integer after = Limits.getHeapSize();
        System.assert(false, 'NO_EXECUTE|' + before + '|' + after);
    }

    @IsTest static void listNoneX() {

        Test.startTest();
        Integer before = Limits.getHeapSize();
        Database.executeBatch(new HeapScopeListNone(), 200);
        Test.stopTest();
        Integer after = Limits.getHeapSize();
        System.assert(false, 'NO_EXECUTE|' + before + '|' + after);
    }

    @IsTest static void listManyX() {

        Test.startTest();
        Integer before = Limits.getHeapSize();
        Database.executeBatch(new HeapScopeListMany(), 200);
        Test.stopTest();
        Integer after = Limits.getHeapSize();
        System.assert(false, 'NO_EXECUTE|' + before + '|' + after);
    }

    @IsTest static void mapsZeroX() {

        Test.startTest();
        Integer before = Limits.getHeapSize();
        Database.executeBatch(new HeapScopeMapsZero(), 200);
        Test.stopTest();
        Integer after = Limits.getHeapSize();
        System.assert(false, 'NO_EXECUTE|' + before + '|' + after);
    }

    @IsTest static void mapsSoloX() {

        Test.startTest();
        Integer before = Limits.getHeapSize();
        Database.executeBatch(new HeapScopeMapsSolo(), 200);
        Test.stopTest();
        Integer after = Limits.getHeapSize();
        System.assert(false, 'NO_EXECUTE|' + before + '|' + after);
    }

    @IsTest static void mapsTrioX() {

        Test.startTest();
        Integer before = Limits.getHeapSize();
        Database.executeBatch(new HeapScopeMapsTrio(), 200);
        Test.stopTest();
        Integer after = Limits.getHeapSize();
        System.assert(false, 'NO_EXECUTE|' + before + '|' + after);
    }

    @IsTest static void mapsNoneX() {

        Test.startTest();
        Integer before = Limits.getHeapSize();
        Database.executeBatch(new HeapScopeMapsNone(), 200);
        Test.stopTest();
        Integer after = Limits.getHeapSize();
        System.assert(false, 'NO_EXECUTE|' + before + '|' + after);
    }

    @IsTest static void mapsManyX() {

        Test.startTest();
        Integer before = Limits.getHeapSize();
        Database.executeBatch(new HeapScopeMapsMany(), 200);
        Test.stopTest();
        Integer after = Limits.getHeapSize();
        System.assert(false, 'NO_EXECUTE|' + before + '|' + after);
    }

    @IsTest static void baseSoloX() {

        Test.startTest();
        Integer before = Limits.getHeapSize();
        Database.executeBatch(new HeapScopeBaseSolo(), 200);
        Test.stopTest();
        Integer after = Limits.getHeapSize();
        System.assert(false, 'NO_EXECUTE|' + before + '|' + after);
    }

    @IsTest static void linkNoneX() {
        Account p = new Account(Name='root'); insert p; insert new Account(Name='child', ParentId=null);
        Test.startTest();
        Integer before = Limits.getHeapSize();
        Database.executeBatch(new HeapScopeLinkNone(), 200);
        Test.stopTest();
        Integer after = Limits.getHeapSize();
        System.assert(false, 'NO_EXECUTE|' + before + '|' + after);
    }

    @IsTest static void linkFullX() {
        Account p = new Account(Name='root'); insert p; insert new Account(Name='child', ParentId=p.Id);
        Test.startTest();
        Integer before = Limits.getHeapSize();
        Database.executeBatch(new HeapScopeLinkFull(), 200);
        Test.stopTest();
        Integer after = Limits.getHeapSize();
        System.assert(false, 'NO_EXECUTE|' + before + '|' + after);
    }

    @IsTest static void emptyCase() {

        Test.startTest();
        Integer before = Limits.getHeapSize();

        Test.stopTest();
        Integer after = Limits.getHeapSize();
        System.assert(false, 'H|' + before + '|' + after);
    }

    @IsTest static void passCheck() {
        Integer before = Limits.getHeapSize();
        Integer after = Limits.getHeapSize();
        System.assert(before > 0 && after > 0);




    }
}

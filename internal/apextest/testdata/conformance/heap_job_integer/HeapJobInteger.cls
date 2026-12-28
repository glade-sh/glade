@IsTest
private class HeapJobInteger {
    @IsTest static void jobEmptyX() {
        Test.startTest();
        System.enqueueJob(new HeapFieldEmpty());
        Test.stopTest();
        System.assert(false, 'NO_EXECUTE');
    }

    @IsTest static void jobNamedX() {
        Test.startTest();
        System.enqueueJob(new HeapFieldNamed());
        Test.stopTest();
        System.assert(false, 'NO_EXECUTE');
    }

    @IsTest static void jobLocalX() {
        Test.startTest();
        System.enqueueJob(new HeapFieldLocal());
        Test.stopTest();
        System.assert(false, 'NO_EXECUTE');
    }

    @IsTest static void jobConstX() {
        Test.startTest();
        System.enqueueJob(new HeapFieldConst());
        Test.stopTest();
        System.assert(false, 'NO_EXECUTE');
    }

    @IsTest static void jobAddedX() {
        Test.startTest();
        System.enqueueJob(new HeapFieldAdded());
        Test.stopTest();
        System.assert(false, 'NO_EXECUTE');
    }

    @IsTest static void passCheck() {
        Integer before = Limits.getHeapSize();
        Integer after = Limits.getHeapSize();
        System.assert(before > 0 && after > 0);

    }
}

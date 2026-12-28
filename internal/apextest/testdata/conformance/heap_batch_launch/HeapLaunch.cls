@IsTest
private class HeapLaunch {
    @IsTest static void emptyCaseXX() {
        Test.startTest();
        Integer before = Limits.getHeapSize();

        Integer h1 = Limits.getHeapSize();

        Integer h2 = Limits.getHeapSize();
        Boolean caught = false;
        try { Test.stopTest(); } catch (Exception e) { caught = true; }
        Integer after = Limits.getHeapSize();
        System.assert(false, 'H|' + before + '|' + h1 + '|' + h2 + '|' + after + '|' + caught);
    }

    @IsTest static void singleBatch() {
        Test.startTest();
        Integer before = Limits.getHeapSize();
        Database.executeBatch(new HeapPlainBatch(), 200);
        Integer h1 = Limits.getHeapSize();

        Integer h2 = Limits.getHeapSize();
        Boolean caught = false;
        try { Test.stopTest(); } catch (Exception e) { caught = true; }
        Integer after = Limits.getHeapSize();
        System.assert(false, 'H|' + before + '|' + h1 + '|' + h2 + '|' + after + '|' + caught);
    }

    @IsTest static void doubleBatch() {
        Test.startTest();
        Integer before = Limits.getHeapSize();
        Database.executeBatch(new HeapPlainBatch(), 200);
        Integer h1 = Limits.getHeapSize();
        Database.executeBatch(new HeapPlainBatch(), 200);
        Integer h2 = Limits.getHeapSize();
        Boolean caught = false;
        try { Test.stopTest(); } catch (Exception e) { caught = true; }
        Integer after = Limits.getHeapSize();
        System.assert(false, 'H|' + before + '|' + h1 + '|' + h2 + '|' + after + '|' + caught);
    }

    @IsTest static void throwBatchX() {
        Test.startTest();
        Integer before = Limits.getHeapSize();
        Database.executeBatch(new HeapThrowBatch(), 200);
        Integer h1 = Limits.getHeapSize();

        Integer h2 = Limits.getHeapSize();
        Boolean caught = false;
        try { Test.stopTest(); } catch (Exception e) { caught = true; }
        Integer after = Limits.getHeapSize();
        System.assert(false, 'H|' + before + '|' + h1 + '|' + h2 + '|' + after + '|' + caught);
    }

    @IsTest static void passCheckXX() {
        Integer before = Limits.getHeapSize();
        Integer after = Limits.getHeapSize();
        System.assert(before > 0 && after > 0);







    }
}

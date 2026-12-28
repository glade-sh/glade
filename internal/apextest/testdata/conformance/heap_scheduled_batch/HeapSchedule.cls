@IsTest
private class HeapSchedule {
    @IsTest static void emptyCase() {
        Test.startTest();
        Integer before = Limits.getHeapSize();

        Integer h1 = Limits.getHeapSize();

        Integer h2 = Limits.getHeapSize();
        Boolean caught = false;
        try { Test.stopTest(); } catch (Exception e) { caught = true; }
        Integer after = Limits.getHeapSize();
        System.assert(false, 'H|' + before + '|' + h1 + '|' + h2 + '|' + after + '|' + caught);
    }

    @IsTest static void name5XXXX() {
        Test.startTest();
        Integer before = Limits.getHeapSize();
        System.scheduleBatch(new HeapTimerBatch(), 'aaaaa', 1);
        Integer h1 = Limits.getHeapSize();

        Integer h2 = Limits.getHeapSize();
        Boolean caught = false;
        try { Test.stopTest(); } catch (Exception e) { caught = true; }
        Integer after = Limits.getHeapSize();
        System.assert(false, 'H|' + before + '|' + h1 + '|' + h2 + '|' + after + '|' + caught);
    }

    @IsTest static void name20XXX() {
        Test.startTest();
        Integer before = Limits.getHeapSize();
        System.scheduleBatch(new HeapTimerBatch(), 'aaaaaaaaaaaaaaaaaaaa', 1);
        Integer h1 = Limits.getHeapSize();

        Integer h2 = Limits.getHeapSize();
        Boolean caught = false;
        try { Test.stopTest(); } catch (Exception e) { caught = true; }
        Integer after = Limits.getHeapSize();
        System.assert(false, 'H|' + before + '|' + h1 + '|' + h2 + '|' + after + '|' + caught);
    }

    @IsTest static void passCheck() {
        Integer before = Limits.getHeapSize();
        Integer after = Limits.getHeapSize();
        System.assert(before > 0 && after > 0);







    }
}

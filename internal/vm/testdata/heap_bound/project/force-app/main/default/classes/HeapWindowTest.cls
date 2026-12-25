@IsTest
private class HeapWindowTest {
    // Jobs and subscribers run with limits of their own. The caller's come back
    // afterwards, with the heap it had. Each method reports what all of them read.
    private static void report() {
        HeapWindowJob.note('end');
        System.assert(false, 'readings ' + String.join(HeapWindowJob.notes, ' '));
    }
    @IsTest static void queueable() {
        List<String> held = new List<String>{ 'before' };
        Test.startTest();
        System.enqueueJob(new HeapWindowJob(1, false));
        held.add('inside ' + Limits.getHeapSize());
        Test.stopTest();
        HeapWindowJob.note('after ' + held.size());
        report();
    }
    @IsTest static void future() {
        Test.startTest();
        for (Integer i = 0; i < 3; i++) { HeapWindowJob.later('future ' + i); }
        Test.stopTest();
        report();
    }
    @IsTest static void failingJob() {
        String part = 'x'.leftPad(200000);
        Integer length = 0;
        Test.startTest();
        System.enqueueJob(new HeapWindowJob(2, true));
        try {
            Test.stopTest();
        } catch (Exception e) {
            length = (part + e.getMessage()).length();
        }
        HeapWindowJob.note('caught ' + length);
        report();
    }
    @IsTest static void subscriber() {
        String part = 'y'.leftPad(200000);
        Integer length = 0;
        for (Integer i = 0; i < 3; i++) {
            length += (part + EventBus.publish(new HeapSignal__e(Text__c = 's' + i)).isSuccess()).length();
            Test.getEventBus().deliver();
            HeapWindowJob.note('published ' + length);
        }
        report();
    }
}

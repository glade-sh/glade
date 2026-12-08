@IsTest private class GateAsyncV {
    @IsTest static void callback() {
        Test.startTest();
        System.enqueueJob(new GateJobsV());
        System.enqueueJob(new GateJobsV.Marked());
        Test.stopTest();
        List<Account> rows = [SELECT Name FROM Account WHERE Name LIKE 'Callback cap %' ORDER BY Name];
        List<String> caps = new List<String>();
        for (Account row : rows) caps.add(row.Name);
        System.assert(false, 'OBS|' + String.join(caps, ','));
    }
    static void queues(Integer n) {
        for (Integer i=0; i<n; i++) System.enqueueJob(new GateJobsV());
    }
    @IsTest static void atFifty() {
        Test.startTest();
        queues(49);
        GateJobsV.deferWork();
        System.assert(false, 'OBS|' + Limits.getQueueableJobs() + ',' + Limits.getFutureCalls());
    }
    @IsTest static void queueFuture() {
        Test.startTest();
        queues(50);
        GateJobsV.deferWork();
        System.assert(false, 'OBS|' + Limits.getQueueableJobs() + ',' + Limits.getFutureCalls());
    }
    @IsTest static void futureQueue() {
        Test.startTest();
        for (Integer i=0; i<50; i++) GateJobsV.deferWork();
        queues(1);
        System.assert(false, 'OBS|' + Limits.getQueueableJobs() + ',' + Limits.getFutureCalls());
    }
    @IsTest static void queueBatch() {
        Test.startTest();
        queues(50);
        Database.executeBatch(new GateBatchV());
        System.assert(false, 'OBS|submitted');
    }
    @IsTest static void overQueue() {
        Test.startTest();
        queues(51);
        System.assert(false, 'OBS|submitted');
    }
    @IsTest static void overFuture() {
        Test.startTest();
        for (Integer i=0; i<51; i++) GateJobsV.deferWork();
        System.assert(false, 'OBS|submitted');
    }
    @IsTest static void bothTypeLimits() {
        queues(50);
        for (Integer i=0; i<50; i++) GateJobsV.deferWork();
        System.assert(false, 'OBS|' + Limits.getQueueableJobs() + ',' + Limits.getFutureCalls());
    }
}

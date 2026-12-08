@IsTest private class R3G6LocatorVERSIONTest {
    @IsTest static void probe() {
        insert new Account(Name='R3G6 locator VERSION');
        Test.startTest();
        Id jobId = Database.executeBatch(new R3G6LocatorVERSION(), 1);
        try {
            Test.stopTest();
        } catch (Exception e) {
            AsyncApexJob job = [SELECT Status, NumberOfErrors, JobItemsProcessed FROM AsyncApexJob WHERE Id=:jobId];
            Integer body = [SELECT COUNT() FROM Account WHERE Name='R3G6 body VERSION'];
            Integer finish = [SELECT COUNT() FROM Account WHERE Name='R3G6 finish VERSION'];
            Integer beforeDelivery = [SELECT COUNT() FROM Account WHERE Name='R3G6 ingress'];
            Test.getEventBus().deliver();
            Integer afterDelivery = [SELECT COUNT() FROM Account WHERE Name='R3G6 ingress'];
            System.assert(false, 'R3G6_BATCH|' + e.getTypeName() + '|' + job.Status + '|' + job.NumberOfErrors + '|' + job.JobItemsProcessed + '|' + body + '|' + finish + '|' + beforeDelivery + '|' + afterDelivery);
        }
        System.assert(false, 'R3G6_BATCH|stop-success');
    }
}

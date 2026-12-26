@IsTest
private class AftT {
    @IsTest
    static void queueableFailNoFrame() {
        System.enqueueJob(new AftQueue('fail'));
        System.debug('SEEN end of the test method');
    }
    @IsTest
    static void queueableFailStartOnly() {
        Test.startTest();
        System.enqueueJob(new AftQueue('fail'));
        System.debug('SEEN end of the test method');
    }
    @IsTest
    static void queueableFailStop() {
        Test.startTest();
        System.enqueueJob(new AftQueue('fail'));
        Test.stopTest();
        System.debug('SEEN end of the test method');
    }
    @IsTest
    static void queueableFutureNoFrame() {
        System.enqueueJob(new AftQueue('future'));
        System.debug('SEEN end of the test method');
    }
    @IsTest
    static void queueableFutureStartOnly() {
        Test.startTest();
        System.enqueueJob(new AftQueue('future'));
        System.debug('SEEN end of the test method');
    }
    @IsTest
    static void queueableFutureStop() {
        Test.startTest();
        System.enqueueJob(new AftQueue('future'));
        Test.stopTest();
        System.debug('SEEN end of the test method');
    }
    @IsTest
    static void queueableTriggerNoFrame() {
        System.enqueueJob(new AftQueue('trigger'));
        System.debug('SEEN end of the test method');
    }
    @IsTest
    static void queueableTriggerStartOnly() {
        Test.startTest();
        System.enqueueJob(new AftQueue('trigger'));
        System.debug('SEEN end of the test method');
    }
    @IsTest
    static void queueableTriggerStop() {
        Test.startTest();
        System.enqueueJob(new AftQueue('trigger'));
        Test.stopTest();
        System.debug('SEEN end of the test method');
    }
    @IsTest
    static void queueableQueueableNoFrame() {
        System.enqueueJob(new AftQueue('queueable'));
        System.debug('SEEN end of the test method');
    }
    @IsTest
    static void queueableQueueableStartOnly() {
        Test.startTest();
        System.enqueueJob(new AftQueue('queueable'));
        System.debug('SEEN end of the test method');
    }
    @IsTest
    static void queueableQueueableStop() {
        Test.startTest();
        System.enqueueJob(new AftQueue('queueable'));
        Test.stopTest();
        System.debug('SEEN end of the test method');
    }
    @IsTest
    static void schedulableFailNoFrame() {
        System.schedule('aft', '0 0 0 1 1 ? 2099', new AftTimed('fail'));
        System.debug('SEEN end of the test method');
    }
    @IsTest
    static void schedulableFailStartOnly() {
        Test.startTest();
        System.schedule('aft', '0 0 0 1 1 ? 2099', new AftTimed('fail'));
        System.debug('SEEN end of the test method');
    }
    @IsTest
    static void schedulableFailStop() {
        Test.startTest();
        System.schedule('aft', '0 0 0 1 1 ? 2099', new AftTimed('fail'));
        Test.stopTest();
        System.debug('SEEN end of the test method');
    }
    @IsTest
    static void schedulableFutureNoFrame() {
        System.schedule('aft', '0 0 0 1 1 ? 2099', new AftTimed('future'));
        System.debug('SEEN end of the test method');
    }
    @IsTest
    static void schedulableFutureStartOnly() {
        Test.startTest();
        System.schedule('aft', '0 0 0 1 1 ? 2099', new AftTimed('future'));
        System.debug('SEEN end of the test method');
    }
    @IsTest
    static void schedulableFutureStop() {
        Test.startTest();
        System.schedule('aft', '0 0 0 1 1 ? 2099', new AftTimed('future'));
        Test.stopTest();
        System.debug('SEEN end of the test method');
    }
    @IsTest
    static void schedulableTriggerNoFrame() {
        System.schedule('aft', '0 0 0 1 1 ? 2099', new AftTimed('trigger'));
        System.debug('SEEN end of the test method');
    }
    @IsTest
    static void schedulableTriggerStartOnly() {
        Test.startTest();
        System.schedule('aft', '0 0 0 1 1 ? 2099', new AftTimed('trigger'));
        System.debug('SEEN end of the test method');
    }
    @IsTest
    static void schedulableTriggerStop() {
        Test.startTest();
        System.schedule('aft', '0 0 0 1 1 ? 2099', new AftTimed('trigger'));
        Test.stopTest();
        System.debug('SEEN end of the test method');
    }
    @IsTest
    static void schedulableQueueableNoFrame() {
        System.schedule('aft', '0 0 0 1 1 ? 2099', new AftTimed('queueable'));
        System.debug('SEEN end of the test method');
    }
    @IsTest
    static void schedulableQueueableStartOnly() {
        Test.startTest();
        System.schedule('aft', '0 0 0 1 1 ? 2099', new AftTimed('queueable'));
        System.debug('SEEN end of the test method');
    }
    @IsTest
    static void schedulableQueueableStop() {
        Test.startTest();
        System.schedule('aft', '0 0 0 1 1 ? 2099', new AftTimed('queueable'));
        Test.stopTest();
        System.debug('SEEN end of the test method');
    }
    @IsTest
    static void batchFailNoFrame() {
        insert new Account(Name = 'a');
        Database.executeBatch(new AftBatch('fail'));
        System.debug('SEEN end of the test method');
    }
    @IsTest
    static void batchFailStartOnly() {
        insert new Account(Name = 'a');
        Test.startTest();
        Database.executeBatch(new AftBatch('fail'));
        System.debug('SEEN end of the test method');
    }
    @IsTest
    static void batchFailStop() {
        insert new Account(Name = 'a');
        Test.startTest();
        Database.executeBatch(new AftBatch('fail'));
        Test.stopTest();
        System.debug('SEEN end of the test method');
    }
    @IsTest
    static void batchQueueableNoFrame() {
        insert new Account(Name = 'a');
        Database.executeBatch(new AftBatch('queueable'));
        System.debug('SEEN end of the test method');
    }
    @IsTest
    static void batchQueueableStartOnly() {
        insert new Account(Name = 'a');
        Test.startTest();
        Database.executeBatch(new AftBatch('queueable'));
        System.debug('SEEN end of the test method');
    }
    @IsTest
    static void batchQueueableStop() {
        insert new Account(Name = 'a');
        Test.startTest();
        Database.executeBatch(new AftBatch('queueable'));
        Test.stopTest();
        System.debug('SEEN end of the test method');
    }
    @IsTest
    static void triggerNoFrame() {
        insert new Contact(LastName = 'aft');
        System.debug('SEEN end of the test method');
    }
    @IsTest
    static void triggerStartOnly() {
        Test.startTest();
        insert new Contact(LastName = 'aft');
        System.debug('SEEN end of the test method');
    }
    @IsTest
    static void triggerStop() {
        Test.startTest();
        insert new Contact(LastName = 'aft');
        Test.stopTest();
        System.debug('SEEN end of the test method');
    }
    @IsTest
    static void directNoFrame() {
        AftLater.call();
        System.debug('SEEN end of the test method');
    }
    @IsTest
    static void directStartOnly() {
        Test.startTest();
        AftLater.call();
        System.debug('SEEN end of the test method');
    }
    @IsTest
    static void directStop() {
        Test.startTest();
        AftLater.call();
        Test.stopTest();
        System.debug('SEEN end of the test method');
    }
    @IsTest
    static void directAsUserNoFrame() {
        System.runAs(new User(Id = UserInfo.getUserId())) {
            AftLater.call();
        }
        System.debug('SEEN end of the test method');
    }
    @IsTest
    static void directAsUserStartOnly() {
        Test.startTest();
        System.runAs(new User(Id = UserInfo.getUserId())) {
            AftLater.call();
        }
        System.debug('SEEN end of the test method');
    }
    @IsTest
    static void directAsUserStop() {
        Test.startTest();
        System.runAs(new User(Id = UserInfo.getUserId())) {
            AftLater.call();
        }
        Test.stopTest();
        System.debug('SEEN end of the test method');
    }
}

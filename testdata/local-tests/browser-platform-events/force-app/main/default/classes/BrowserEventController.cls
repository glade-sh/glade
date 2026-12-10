public with sharing class BrowserEventController {
    private class FailedPublication implements Queueable {
        private String message;

        public FailedPublication(String message) {
            this.message = message;
        }

        public void execute(QueueableContext context) {
            publish(message, 'fail');
        }
    }

    @AuraEnabled
    public static void publish(String message, String outcome) {
        if (outcome == 'failedJob') {
            System.enqueueJob(new FailedPublication(message));
            return;
        }
        Savepoint point = Database.setSavepoint();
        insert new Account(Name = message);
        for (Database.SaveResult result : EventBus.publish(new List<BrowserCommitted__e>{
            new BrowserCommitted__e(Message__c = message + ' first'),
            new BrowserCommitted__e(Message__c = message + ' second')
        })) {
            if (!result.isSuccess()) {
                throw new IllegalArgumentException('Could not enqueue deferred event.');
            }
        }
        if (!EventBus.publish(new BrowserImmediate__e(Message__c = message)).isSuccess()) {
            throw new IllegalArgumentException('Could not enqueue immediate event.');
        }
        if (outcome == 'rollback') {
            Database.rollback(point);
        } else if (outcome == 'fail') {
            throw new IllegalArgumentException('The action failed after publishing.');
        }
    }
}

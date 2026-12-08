public class ProbePublishBatch implements Database.Batchable<SObject> {
    private Id accountId;
    public ProbePublishBatch(Id testId) {
        accountId = testId;
    }
    public Database.QueryLocator start(Database.BatchableContext ctx) {
        return Database.getQueryLocator([SELECT Id FROM Account WHERE Id = :accountId]);
    }
    public void execute(Database.BatchableContext ctx, List<Account> scope) {
        Database.SaveResult sent = EventBus.publish(new ProbeEvent__e(RecordId__c = scope[0].Id));
        System.assert(sent.isSuccess());
    }
    public void finish(Database.BatchableContext ctx) {}
}

public class G2pBatch20 implements Database.Batchable<SObject> {
    public Database.QueryLocator start(Database.BatchableContext context) {
        return Database.getQueryLocator([SELECT Id FROM Account WHERE Name='G2p113-batch-seed']);
    }
    public void execute(Database.BatchableContext context, List<SObject> scope) {
        insert new Account(Name='G2p113-batch-20', Description=G2pUtil.bit(G2pPrefs__c.getOrgDefaults() == null));
    }
    public void finish(Database.BatchableContext context) {}
}

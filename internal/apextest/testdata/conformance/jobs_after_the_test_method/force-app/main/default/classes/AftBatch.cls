public class AftBatch implements Database.Batchable<SObject> {
    String next;
    public AftBatch(String next) {
        this.next = next;
    }
    public Database.QueryLocator start(Database.BatchableContext c) {
        return Database.getQueryLocator('SELECT Id FROM Account');
    }
    public void execute(Database.BatchableContext c, List<SObject> scope) {
        AftAct.act('batch', next);
    }
    public void finish(Database.BatchableContext c) {
        System.debug('SEEN finish');
    }
}

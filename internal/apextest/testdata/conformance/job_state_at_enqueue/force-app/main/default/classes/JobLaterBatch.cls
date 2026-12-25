public class JobLaterBatch implements Database.Batchable<SObject> {
    public Database.QueryLocator start(Database.BatchableContext c) { return Database.getQueryLocator('SELECT Id FROM Account'); }
    public void execute(Database.BatchableContext c, List<SObject> scope) { }
    public void finish(Database.BatchableContext c) { JobLater.call(); }
}

public abstract class BatAbstract implements Database.Batchable<SObject> {
    public Database.QueryLocator start(Database.BatchableContext c) { return Database.getQueryLocator('SELECT Id, Description FROM Account'); }
    public abstract void execute(Database.BatchableContext c, List<SObject> scope);
    public void finish(Database.BatchableContext c) { }
}

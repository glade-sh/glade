public class BatIterableOnly implements Database.Batchable<SObject> {
    public Database.QueryLocator start(Database.BatchableContext c) { return Database.getQueryLocator('SELECT Id, Description FROM Account'); }
    public void execute(Database.BatchableContext c, Iterable<SObject> scope) { BatRun.mark(new List<SObject>(), 'iterable'); }
    public void finish(Database.BatchableContext c) { }
}

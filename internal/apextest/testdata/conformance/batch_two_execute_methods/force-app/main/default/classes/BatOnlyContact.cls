public class BatOnlyContact implements Database.Batchable<SObject> {
    public Database.QueryLocator start(Database.BatchableContext c) { return Database.getQueryLocator('SELECT Id, Description FROM Account'); }
    public void execute(Database.BatchableContext c, List<Contact> scope) { BatRun.mark(scope, 'contact'); }
    public void finish(Database.BatchableContext c) { }
}

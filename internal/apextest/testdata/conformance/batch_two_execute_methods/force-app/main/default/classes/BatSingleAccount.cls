public class BatSingleAccount implements Database.Batchable<SObject> {
    public Database.QueryLocator start(Database.BatchableContext c) { return Database.getQueryLocator('SELECT Id, Description FROM Account'); }
    public void execute(Database.BatchableContext c, SObject scope) { BatRun.mark(new List<SObject>(), 'single'); }
    public void execute(Database.BatchableContext c, List<Account> scope) { BatRun.mark(scope, 'account'); }
    public void finish(Database.BatchableContext c) { }
}

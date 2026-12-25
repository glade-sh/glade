public class BatContactsSObjectFirst implements Database.Batchable<SObject> {
    public Database.QueryLocator start(Database.BatchableContext c) { return Database.getQueryLocator('SELECT Id FROM Contact'); }
    public void execute(Database.BatchableContext c, List<SObject> scope) { BatRun.mark(scope, 'sobject'); }
    public void execute(Database.BatchableContext c, List<Account> scope) { BatRun.mark(scope, 'account'); }
    public void finish(Database.BatchableContext c) { }
}

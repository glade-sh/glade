public class BatMixedAccountFirst implements Database.Batchable<SObject> {
    public Iterable<SObject> start(Database.BatchableContext c) { List<SObject> mixed = new List<SObject>(); mixed.addAll(BatRun.accounts()); mixed.addAll([SELECT Id FROM Contact]); return mixed; }
    public void execute(Database.BatchableContext c, List<Account> scope) { BatRun.mark(scope, 'account'); }
    public void execute(Database.BatchableContext c, List<SObject> scope) { BatRun.mark(scope, 'sobject'); }
    public void finish(Database.BatchableContext c) { }
}

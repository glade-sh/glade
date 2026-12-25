public class BatPlainAccountFirst implements Database.Batchable<SObject> {
    public Iterable<SObject> start(Database.BatchableContext c) { List<SObject> plain = new List<SObject>(); plain.addAll(BatRun.accounts()); return plain; }
    public void execute(Database.BatchableContext c, List<Account> scope) { BatRun.mark(scope, 'account'); }
    public void execute(Database.BatchableContext c, List<SObject> scope) { BatRun.mark(scope, 'sobject'); }
    public void finish(Database.BatchableContext c) { }
}

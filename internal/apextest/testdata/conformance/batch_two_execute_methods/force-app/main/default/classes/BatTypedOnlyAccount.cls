public class BatTypedOnlyAccount implements Database.Batchable<Account> {
    public Iterable<Account> start(Database.BatchableContext c) { return BatRun.accounts(); }
    public void execute(Database.BatchableContext c, List<Account> scope) { BatRun.mark(scope, 'account'); }
    public void finish(Database.BatchableContext c) { }
}

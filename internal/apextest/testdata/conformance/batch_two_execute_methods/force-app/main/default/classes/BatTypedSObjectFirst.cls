public class BatTypedSObjectFirst implements Database.Batchable<Account> {
    public Iterable<Account> start(Database.BatchableContext c) { return BatRun.accounts(); }
    public void execute(Database.BatchableContext c, List<SObject> scope) { BatRun.mark(scope, 'sobject'); }
    public void execute(Database.BatchableContext c, List<Account> scope) { BatRun.mark(scope, 'account'); }
    public void finish(Database.BatchableContext c) { }
}

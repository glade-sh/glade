public class BatIterSObjectFirst implements Database.Batchable<SObject> {
    public Iterable<SObject> start(Database.BatchableContext c) { return BatRun.rows(); }
    public void execute(Database.BatchableContext c, List<SObject> scope) { BatRun.mark(scope, 'sobject'); }
    public void execute(Database.BatchableContext c, List<Account> scope) { BatRun.mark(scope, 'account'); }
    public void finish(Database.BatchableContext c) { }
}

public class GateBatchV implements Database.Batchable<Account> {
    public Iterable<Account> start(Database.BatchableContext context) { return new List<Account>(); }
    public void execute(Database.BatchableContext context, List<Account> scope) {}
    public void finish(Database.BatchableContext context) {}
}

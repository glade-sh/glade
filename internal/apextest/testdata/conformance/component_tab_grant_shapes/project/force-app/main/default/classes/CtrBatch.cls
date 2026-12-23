public class CtrBatch implements Database.Batchable<Integer> {
    public Iterable<Integer> start(Database.BatchableContext context) { return new List<Integer>{1}; }
    public void execute(Database.BatchableContext context, List<Integer> scope) { CtrHelper.lastValue = CtrHelper.obs(); }
    public void finish(Database.BatchableContext context) {}
}

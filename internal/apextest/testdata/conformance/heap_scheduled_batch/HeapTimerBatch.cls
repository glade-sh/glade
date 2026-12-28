public class HeapTimerBatch implements Database.Batchable<Integer> {
    public Iterable<Integer> start(Database.BatchableContext c) {
        return new List<Integer>{1};
    }
    public void execute(Database.BatchableContext c, List<Integer> scope) {

    }
    public void finish(Database.BatchableContext c) {}
}

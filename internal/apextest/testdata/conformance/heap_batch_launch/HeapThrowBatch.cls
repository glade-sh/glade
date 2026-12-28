public class HeapThrowBatch implements Database.Batchable<Integer> {
    public Iterable<Integer> start(Database.BatchableContext c) {
        return new List<Integer>{1};
    }
    public void execute(Database.BatchableContext c, List<Integer> scope) {
        throw new IllegalArgumentException('probe');
    }
    public void finish(Database.BatchableContext c) {}
}

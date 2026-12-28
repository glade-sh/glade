public class HeapScopeBaseSolo implements Database.Batchable<Integer> {
    public Iterable<Integer> start(Database.BatchableContext c) {
        return new List<Integer>{1};
    }
    public void execute(Database.BatchableContext c, List<Integer> scope) {
        Integer before = Limits.getHeapSize();
        Integer after = Limits.getHeapSize();
        System.assert(false, 'H|' + before + '|' + after + '|' + scope.size());
    }
    public void finish(Database.BatchableContext c) {}
}

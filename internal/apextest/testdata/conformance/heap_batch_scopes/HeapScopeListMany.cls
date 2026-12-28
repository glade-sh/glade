public class HeapScopeListMany implements Database.Batchable<List<Integer>> {
    public Iterable<List<Integer>> start(Database.BatchableContext c) {
        return new List<List<Integer>>{new List<Integer>{1}, new List<Integer>{1}, new List<Integer>{1}};
    }
    public void execute(Database.BatchableContext c, List<List<Integer>> scope) {
        Integer before = Limits.getHeapSize();
        Integer after = Limits.getHeapSize();
        System.assert(false, 'H|' + before + '|' + after + '|' + scope.size());
    }
    public void finish(Database.BatchableContext c) {}
}

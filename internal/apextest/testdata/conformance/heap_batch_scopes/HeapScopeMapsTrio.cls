public class HeapScopeMapsTrio implements Database.Batchable<Map<String, Integer>> {
    public Iterable<Map<String, Integer>> start(Database.BatchableContext c) {
        return new List<Map<String, Integer>>{new Map<String, Integer>{'a'=>1, 'b'=>2, 'c'=>3}};
    }
    public void execute(Database.BatchableContext c, List<Map<String, Integer>> scope) {
        Integer before = Limits.getHeapSize();
        Integer after = Limits.getHeapSize();
        System.assert(false, 'H|' + before + '|' + after + '|' + scope.size());
    }
    public void finish(Database.BatchableContext c) {}
}

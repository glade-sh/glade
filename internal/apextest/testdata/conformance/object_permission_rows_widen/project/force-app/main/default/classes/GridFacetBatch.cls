public class GridFacetBatch implements Database.Batchable<Integer> {
 public Iterable<Integer> start(Database.BatchableContext c) { return new List<Integer>{1}; }
 public void execute(Database.BatchableContext c, List<Integer> scope) { GridFacets.batchRow=GridFacets.typed(); }
 public void finish(Database.BatchableContext c) {}
}

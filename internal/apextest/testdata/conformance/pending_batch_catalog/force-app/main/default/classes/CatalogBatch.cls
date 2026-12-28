public class CatalogBatch implements Database.Batchable<SObject> {
    public Iterable<SObject> start(Database.BatchableContext c) { return new List<SObject>(); }
    public void execute(Database.BatchableContext c, List<SObject> records) {}
    public void finish(Database.BatchableContext c) {}
}

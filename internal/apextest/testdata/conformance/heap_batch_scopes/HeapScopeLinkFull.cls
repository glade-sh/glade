public class HeapScopeLinkFull implements Database.Batchable<SObject> {
    public Database.QueryLocator start(Database.BatchableContext c) {
        return Database.getQueryLocator('SELECT Id, Parent.Name FROM Account WHERE Name = \'child\'');
    }
    public void execute(Database.BatchableContext c, List<SObject> scope) {
        Integer before = Limits.getHeapSize();
        Integer after = Limits.getHeapSize();
        System.assert(false, 'H|' + before + '|' + after + '|' + scope.size());
    }
    public void finish(Database.BatchableContext c) {}
}

public class JobIterable implements Database.Batchable<SObject> {
    public Database.QueryLocator start(Database.BatchableContext c) { return Database.getQueryLocator([SELECT Id FROM Contact]); }
    public void execute(Database.BatchableContext c, List<SObject> scope) { insert new Account(Name = 'list ' + scope.size()); }
    public void execute(Database.BatchableContext c, Iterable<SObject> scope) {
        Integer total = 0;
        for (SObject item : scope) { total++; }
        insert new Account(Name = 'iterable ' + total);
    }
    public void finish(Database.BatchableContext c) {}
}

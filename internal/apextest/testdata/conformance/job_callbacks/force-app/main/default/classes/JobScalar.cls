public class JobScalar implements Database.Batchable<SObject> {
    public Database.QueryLocator start(Database.BatchableContext c) { return Database.getQueryLocator([SELECT Id, LastName FROM Contact ORDER BY LastName]); }
    public void execute(Database.BatchableContext c, List<SObject> scope) { insert new Account(Name = 'list ' + scope.size()); }
    public void execute(Database.BatchableContext c, SObject scope) {
        Object actual = scope;
        String shape = actual == null ? 'null' : actual instanceof List<SObject> ? 'list' : actual instanceof Contact ? 'contact' : 'other';
        insert new Account(Name = shape + ' ' + (shape == 'contact' ? (String)scope.get('LastName') : 'none'));
    }
    public void finish(Database.BatchableContext c) {}
}

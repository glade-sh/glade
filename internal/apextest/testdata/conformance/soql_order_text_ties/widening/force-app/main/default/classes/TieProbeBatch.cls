public class TieProbeBatch implements Database.Batchable<SObject>, Database.Stateful {
    Set<Id> ids;
    List<Account> seen = new List<Account>();
    public TieProbeBatch(Set<Id> ids) { this.ids = ids; }
    public Database.QueryLocator start(Database.BatchableContext ctx) {
        Set<Id> pick = ids;
        return Database.getQueryLocator('SELECT Id, Name FROM Account WHERE Id IN :pick ORDER BY Name');
    }
    public void execute(Database.BatchableContext ctx, List<SObject> scope) {
        seen.addAll((List<Account>) scope);
    }
    public void finish(Database.BatchableContext ctx) {
        TieProbeKit.log('batch', 'asc=' + TieProbeKit.labels(seen, ids));
    }
}

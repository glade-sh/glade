public class ShrBatch implements Database.Batchable<SObject> {
    public Database.QueryLocator start(Database.BatchableContext c) {
        return Database.getQueryLocator('SELECT Id, LastName, Account.Name FROM Contact WHERE Account.Name = \'acc\' ORDER BY LastName');
    }
    public void execute(Database.BatchableContext c, List<Contact> scope) {
        ShrRun.log.add(ShrRun.two(scope[0], scope[1]));
    }
    public void finish(Database.BatchableContext c) {
    }
}

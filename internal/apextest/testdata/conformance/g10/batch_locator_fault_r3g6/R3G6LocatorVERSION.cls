public class R3G6LocatorVERSION implements Database.Batchable<SObject>, Database.RaisesPlatformEvents {
    public Database.QueryLocator start(Database.BatchableContext c) {
        return Database.getQueryLocator([SELECT Id FROM Account WHERE Name = 'R3G6 locator VERSION']);
    }
    public void execute(Database.BatchableContext c, List<SObject> scope) {
        insert new Account(Name='R3G6 body VERSION');
        throw new IllegalArgumentException('R3G6 execute fault VERSION');
    }
    public void finish(Database.BatchableContext c) {
        insert new Account(Name='R3G6 finish VERSION');
    }
}

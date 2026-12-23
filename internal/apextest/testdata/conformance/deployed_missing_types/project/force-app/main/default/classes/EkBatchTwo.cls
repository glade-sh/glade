public class EkBatchTwo implements Database.Batchable<SObject> {
  public Database.QueryLocator start(Database.BatchableContext c) { return Database.getQueryLocator([SELECT Id FROM Zed__c]); }
  public void execute(Database.BatchableContext c, List<Zed__c> zs) { delete zs; }
  public void finish(Database.BatchableContext c) { }
}

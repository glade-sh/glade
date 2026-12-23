public class EkBatchOne implements Database.Batchable<Zed__c> {
  Zed__c f;
  public Iterable<Zed__c> start(Database.BatchableContext c) { return null; }
  public void execute(Database.BatchableContext c, List<Zed__c> zs) { String s = nope; }
  public void finish(Database.BatchableContext c) { String s = nope; }
}

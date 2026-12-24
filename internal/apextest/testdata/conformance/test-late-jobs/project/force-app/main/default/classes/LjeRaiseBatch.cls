public class LjeRaiseBatch implements Database.Batchable<SObject>, Database.RaisesPlatformEvents {
  public Iterable<SObject> start(Database.BatchableContext c) { return new List<SObject>{ new Contact(LastName = 'x') }; }
  public void execute(Database.BatchableContext c, List<SObject> rows) { LjeLog.act('r1'); }
  public void finish(Database.BatchableContext c) { }
}

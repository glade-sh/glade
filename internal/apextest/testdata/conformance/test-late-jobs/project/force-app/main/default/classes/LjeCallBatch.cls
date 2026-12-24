public class LjeCallBatch implements Database.Batchable<SObject>, Database.AllowsCallouts {
  String name; Integer size;
  public LjeCallBatch(String n) { name = n; size = 1; }
  public void execute(Database.BatchableContext c, List<SObject> rows) { LjeLog.act(name); }
  public void finish(Database.BatchableContext c) { LjeLog.act(name + '.finish'); }
  public Iterable<SObject> start(Database.BatchableContext c) { LjeLog.act(name + '.start'); List<SObject> out = new List<SObject>(); for (Integer i = 0; i < size; i++) { out.add(new Contact(LastName = 'x' + i)); } return out; }
}

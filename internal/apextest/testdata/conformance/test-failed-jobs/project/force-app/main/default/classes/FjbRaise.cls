public class FjbRaise implements Database.Batchable<SObject>, Database.RaisesPlatformEvents {
  String name; Integer size = 1;
  public FjbRaise(String n) { name = n; }
  public FjbRaise(String n, Integer s) { name = n; size = s; }
  public Iterable<SObject> start(Database.BatchableContext c) { FjbLog.act(name + '.start'); List<SObject> out = new List<SObject>(); for (Integer i = 0; i < size; i++) { out.add(new Contact(LastName = 'x' + i)); } return out; }
  public void execute(Database.BatchableContext c, List<SObject> rows) { FjbLog.act(name); }
  public void finish(Database.BatchableContext c) { FjbLog.act(name + '.finish'); }
}

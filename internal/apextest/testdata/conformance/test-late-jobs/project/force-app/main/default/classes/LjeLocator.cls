public class LjeLocator implements Database.Batchable<SObject> {
  String name; Integer size;
  public LjeLocator(String n) { name = n; }
  public void execute(Database.BatchableContext c, List<SObject> rows) { LjeLog.act(name); }
  public void finish(Database.BatchableContext c) { LjeLog.act(name + '.finish'); }
  public Database.QueryLocator start(Database.BatchableContext c) { LjeLog.act(name + '.start'); return Database.getQueryLocator('SELECT Id FROM Account LIMIT 1'); }
}

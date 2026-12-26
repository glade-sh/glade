public class FjbWide implements Database.Batchable<SObject> {
  String name; Integer size = 1;
  public FjbWide(String n) { name = n; }
  public FjbWide(String n, Integer s) { name = n; size = s; }
  public Database.QueryLocator start(Database.BatchableContext c) { FjbLog.act(name + '.start'); return Database.getQueryLocator('SELECT Id FROM Account ORDER BY Name'); }
  public void execute(Database.BatchableContext c, List<SObject> rows) { FjbLog.act(name); }
  public void finish(Database.BatchableContext c) { FjbLog.act(name + '.finish'); }
}

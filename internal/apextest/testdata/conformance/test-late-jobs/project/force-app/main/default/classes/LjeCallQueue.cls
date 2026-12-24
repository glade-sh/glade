public class LjeCallQueue implements Queueable, Database.AllowsCallouts {
  String name;
  public LjeCallQueue(String n) { name = n; }
  public void execute(QueueableContext c) { LjeLog.act(name); }
}

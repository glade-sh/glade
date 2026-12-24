public class LjeQueue implements Queueable {
  String name;
  public LjeQueue(String n) { name = n; }
  public void execute(QueueableContext c) { LjeLog.act(name); }
}

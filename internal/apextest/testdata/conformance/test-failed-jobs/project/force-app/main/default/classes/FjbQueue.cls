public class FjbQueue implements Queueable {
  String name;
  public FjbQueue(String n) { name = n; }
  public void execute(QueueableContext c) { FjbLog.act(name); }
}

public class LjeSched implements Schedulable {
  String name;
  public LjeSched(String n) { name = n; }
  public void execute(SchedulableContext c) { LjeLog.act(name); }
}

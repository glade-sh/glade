public class LjeOuter {
  public class Nested implements Schedulable {
    String name;
    public Nested(String n) { name = n; }
    public void execute(SchedulableContext c) { LjeLog.act(name); }
  }
}

public class FjbSched implements Schedulable {
  String name;
  public FjbSched(String n) { name = n; }
  public void execute(SchedulableContext c) { FjbLog.act(name); }
}

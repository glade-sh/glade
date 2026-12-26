public class FjbFinal implements Finalizer {
  String name;
  public FjbFinal(String n) { name = n; }
  public void execute(FinalizerContext c) { FjbLog.seen.add(name + ' ' + c.getResult()); FjbLog.act(name); }
}

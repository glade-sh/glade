public class LjeFinal implements Finalizer {
  String name;
  public LjeFinal(String n) { name = n; }
  public void execute(FinalizerContext c) { LjeLog.seen.add(String.valueOf(c.getResult())); LjeLog.act(name); }
}

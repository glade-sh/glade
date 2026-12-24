public class LjeFuture {
  @future public static void go(String name) { LjeLog.act(name); }
  @future(callout=true) public static void call(String name) { LjeLog.act(name); }
}

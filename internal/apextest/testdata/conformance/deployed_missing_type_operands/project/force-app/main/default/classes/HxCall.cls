public class HxCall {
  public class Foo { public Integer v; public Foo(Integer i, String s) { } }
  static void take(Integer i, String s) { }
  static String give(Integer i) { return null; }
  static void go(Zork z, String s, Account a, List<String> l, Integer n, Boolean b, Map<String, Integer> m) {
    take(1, z == null);
    s.noSuch(z == null);
    HxCall.take(1, z == null);
    give(z == null);
    s = give(z == null);
    Object f = new Foo(1, z == null);
    l.add(z == null);
    System.debug(z == null, 1, 2);
    n = s.indexOf(z == null);
    noSuchAtAll(z == null);
    String.valueOf(z == null).nope();
    take(nope, z == null);
    m.put(z == null, 1);
    HxCall.missing(z == null);
  }
}

public class HxCoal {
  public class Foo { public Integer v; public Foo(Integer i, String s) { } }
  static void take(Integer i, String s) { }
  static String give(Integer i) { return null; }
  static void go(Zork z, String s, Account a, List<String> l, Integer n, Boolean b, Map<String, Integer> m) {
    s = (z == null) ?? 'a';
    a.Name = String.valueOf(z == null) + 1;
    n = String.valueOf(z == null);
    s = a?.Name.nope(z == null);
    (z == null).foo();
    n = (z == null).foo;
  }
}

public class HxOps {
  public class Foo { public Integer v; public Foo(Integer i, String s) { } }
  static void take(Integer i, String s) { }
  static String give(Integer i) { return null; }
  static void go(Zork z, String s, Account a, List<String> l, Integer n, Boolean b, Map<String, Integer> m) {
    b = !(z == null);
    n = -(z == null);
    b = (z == null) && s;
    b = (z == null) > 1;
    b = (z == null) == s;
    b = s instanceof String && z == null;
    s = (z == null) ? 1 : 2;
    n = (z == null) ? 1 : s;
    s = (String) (z == null);
    n = (Integer) (z == null);
    b = (z == null) instanceof String;
    b = ((z == null) + 1) == 2;
    n = s ? 1 : (z == null) ? 1 : 2;
    b = n || (z == null);
  }
}

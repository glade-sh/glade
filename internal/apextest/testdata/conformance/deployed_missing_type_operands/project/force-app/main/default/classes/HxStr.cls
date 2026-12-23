public class HxStr {
  public class Foo { public Integer v; public Foo(Integer i, String s) { } }
  static void take(Integer i, String s) { }
  static String give(Integer i) { return null; }
  static void go(Zork z, String s, Account a, List<String> l, Integer n, Boolean b, Map<String, Integer> m) {
    take(1, 'a' + z);
    n = 'a' + z;
    s.noSuch('a' + z);
    n = s.length('a' + z);
    take('a' + z, 'b');
    a.NumberOfEmployees = 'a' + z;
  }
}

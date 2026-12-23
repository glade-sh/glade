public class HxNew {
  public class Foo { public Integer v; public Foo(Integer i, String s) { } }
  static void take(Integer i, String s) { }
  static String give(Integer i) { return null; }
  static void go(Zork z, String s, Account a, List<String> l, Integer n, Boolean b, Map<String, Integer> m) {
    List<String> x1 = new List<String>{ z == null };
    Set<Integer> x2 = new Set<Integer>{ 1, z == null };
    Map<String, Integer> x3 = new Map<String, Integer>{ z == null => 1 };
    Map<String, Integer> x4 = new Map<String, Integer>{ 'a' => z == null };
    Integer[] x5 = new Integer[z == null];
    Account x6 = new Account(Name = (z == null));
    Account x7 = new Account(Nope__c = (z == null));
    Object x8 = new Foo(z == null, 1);
    List<Boolean> x9 = new List<Boolean>{ z == null };
  }
}

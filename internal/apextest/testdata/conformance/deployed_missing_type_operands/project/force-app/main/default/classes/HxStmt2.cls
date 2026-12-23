public class HxStmt2 {
  public class Foo { public Integer v; public Foo(Integer i, String s) { } }
  static void take(Integer i, String s) { }
  static String give(Integer i) { return null; }
  static void go(Zork z, String s, Account a, List<String> l, Integer n, Boolean b, Map<String, Integer> m) {
    if ((z == null) + 1) { }
    while (z == null ? 1 : 2) { }
    for (String t : z == null) { }
    switch on (z == null) { when 1 { n = 1; } }
    System.runAs(z == null) { n = 2; }
    insert (z == null);
    for (Integer i = 0; i + (z == null); i++) { }
    l = [SELECT Id FROM Account WHERE Name = :(z == null)];
    a = [SELECT Id FROM Account WHERE NumberOfEmployees = :(z == null)];
    return (z == null);
  }
}

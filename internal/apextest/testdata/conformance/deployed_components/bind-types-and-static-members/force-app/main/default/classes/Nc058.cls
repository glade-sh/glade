public class Nc058 {
  public static void m() {
    Decimal q; List<Account> l = [SELECT Id FROM Account LIMIT :q];
  }
}

public class Nc059 {
  public static void m() {
    Decimal q; List<Account> l = [SELECT Id FROM Account LIMIT 1 OFFSET :q];
  }
}

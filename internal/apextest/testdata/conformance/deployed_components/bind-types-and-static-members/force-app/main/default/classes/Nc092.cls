public class Nc092 {
  public static void m() {
    Object q; List<Account> l = [SELECT Id FROM Account LIMIT 1 OFFSET :q];
  }
}

public class Nc202 {
  public static void m() {
    Long q; List<Account> l = [SELECT Id FROM Account LIMIT 1 OFFSET :q];
  }
}

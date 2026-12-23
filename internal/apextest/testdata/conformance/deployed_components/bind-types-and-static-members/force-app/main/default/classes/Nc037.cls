public class Nc037 {
  public static void m() {
    String q; List<Account> l = [SELECT Id FROM Account LIMIT 1 OFFSET :q];
  }
}

public class Nc081 {
  public static void m() {
    Boolean q; List<Account> l = [SELECT Id FROM Account LIMIT 1 OFFSET :q];
  }
}

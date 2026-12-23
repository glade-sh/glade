public class Nc070 {
  public static void m() {
    Date q; List<Account> l = [SELECT Id FROM Account LIMIT 1 OFFSET :q];
  }
}

public class Nc004 {
  public static void m() {
    Nce q; List<Account> l = [SELECT Id FROM Account LIMIT 1 OFFSET :q];
  }
}

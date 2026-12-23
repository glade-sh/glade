public class Nc026 {
  public static void m() {
    Ncx q; List<Account> l = [SELECT Id FROM Account LIMIT 1 OFFSET :q];
  }
}

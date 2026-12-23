public class Nc048 {
  public static void m() {
    Id q; List<Account> l = [SELECT Id FROM Account LIMIT 1 OFFSET :q];
  }
}

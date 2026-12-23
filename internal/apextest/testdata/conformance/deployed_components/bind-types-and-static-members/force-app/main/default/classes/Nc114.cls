public class Nc114 {
  public static void m() {
    Contact q; List<Account> l = [SELECT Id FROM Account LIMIT 1 OFFSET :q];
  }
}

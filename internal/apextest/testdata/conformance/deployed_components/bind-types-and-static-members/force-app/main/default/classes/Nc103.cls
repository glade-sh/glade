public class Nc103 {
  public static void m() {
    SObject q; List<Account> l = [SELECT Id FROM Account LIMIT 1 OFFSET :q];
  }
}

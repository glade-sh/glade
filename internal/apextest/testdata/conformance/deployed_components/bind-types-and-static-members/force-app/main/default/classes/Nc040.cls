public class Nc040 {
  public static void m() {
    String q; List<Account> l = [SELECT Id FROM Account WHERE Name = :q];
  }
}

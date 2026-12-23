public class Nc033 {
  public static void m() {
    String q; List<Account> l = [SELECT Id FROM Account WHERE Id = :q];
  }
}

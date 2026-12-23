public class Nc038 {
  public static void m() {
    String q; List<Account> l = [SELECT Id FROM Account WHERE CreatedDate = :q];
  }
}

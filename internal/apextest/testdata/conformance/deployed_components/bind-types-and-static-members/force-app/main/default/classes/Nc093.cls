public class Nc093 {
  public static void m() {
    Object q; List<Account> l = [SELECT Id FROM Account WHERE CreatedDate = :q];
  }
}

public class Nc082 {
  public static void m() {
    Boolean q; List<Account> l = [SELECT Id FROM Account WHERE CreatedDate = :q];
  }
}

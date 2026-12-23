public class Nc049 {
  public static void m() {
    Id q; List<Account> l = [SELECT Id FROM Account WHERE CreatedDate = :q];
  }
}

public class Nb34 {
  public static void m() {
    Account q; List<Account> l = [SELECT Id FROM Account WHERE Id = :q];
  }
}

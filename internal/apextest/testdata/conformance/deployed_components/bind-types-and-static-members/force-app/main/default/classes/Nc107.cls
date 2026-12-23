public class Nc107 {
  public static void m() {
    SObject q; List<Account> l = [SELECT Id FROM Account WHERE AnnualRevenue = :q];
  }
}

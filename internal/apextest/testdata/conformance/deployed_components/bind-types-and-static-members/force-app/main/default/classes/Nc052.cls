public class Nc052 {
  public static void m() {
    Id q; List<Account> l = [SELECT Id FROM Account WHERE AnnualRevenue = :q];
  }
}

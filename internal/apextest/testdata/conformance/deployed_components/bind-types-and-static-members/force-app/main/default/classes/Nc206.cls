public class Nc206 {
  public static void m() {
    Long q; List<Account> l = [SELECT Id FROM Account WHERE AnnualRevenue = :q];
  }
}

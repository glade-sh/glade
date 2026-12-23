public class Nc085 {
  public static void m() {
    Boolean q; List<Account> l = [SELECT Id FROM Account WHERE AnnualRevenue = :q];
  }
}

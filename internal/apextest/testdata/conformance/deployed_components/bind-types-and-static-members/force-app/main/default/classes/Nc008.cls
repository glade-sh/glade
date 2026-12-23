public class Nc008 {
  public static void m() {
    Nce q; List<Account> l = [SELECT Id FROM Account WHERE AnnualRevenue = :q];
  }
}

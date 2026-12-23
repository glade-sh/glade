public class Nc063 {
  public static void m() {
    Decimal q; List<Account> l = [SELECT Id FROM Account WHERE AnnualRevenue = :q];
  }
}

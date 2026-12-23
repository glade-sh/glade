public class Nc041 {
  public static void m() {
    String q; List<Account> l = [SELECT Id FROM Account WHERE AnnualRevenue = :q];
  }
}

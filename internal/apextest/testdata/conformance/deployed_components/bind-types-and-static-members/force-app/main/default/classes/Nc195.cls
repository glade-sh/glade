public class Nc195 {
  public static void m() {
    Double q; List<Account> l = [SELECT Id FROM Account WHERE AnnualRevenue = :q];
  }
}

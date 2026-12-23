public class Nb14 {
  public static void m() {
    List<Account> l = [SELECT MAX(AnnualRevenue) f FROM Account];
  }
}

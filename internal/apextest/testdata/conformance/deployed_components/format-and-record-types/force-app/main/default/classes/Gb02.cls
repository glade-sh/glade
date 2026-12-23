public class Gb02 {
  public static void m() {
    List<Account> l = [SELECT FORMAT(MAX(AnnualRevenue)) f FROM Account];
  }
}

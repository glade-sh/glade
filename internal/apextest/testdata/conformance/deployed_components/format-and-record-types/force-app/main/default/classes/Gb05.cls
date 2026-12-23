public class Gb05 {
  public static void m() {
    List<Account> l = [SELECT FORMAT(convertCurrency(AnnualRevenue)) f FROM Account];
  }
}

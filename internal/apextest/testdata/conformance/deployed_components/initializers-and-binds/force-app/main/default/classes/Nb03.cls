public class Nb03 {
  public static void m() {
    List<Account> l = [SELECT FORMAT(convertCurrency(AnnualRevenue)) FROM Account];
  }
}

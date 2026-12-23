public class Nb00 {
  public static void m() {
    List<AggregateResult> l = [SELECT convertCurrency(MAX(AnnualRevenue)) FROM Account];
  }
}

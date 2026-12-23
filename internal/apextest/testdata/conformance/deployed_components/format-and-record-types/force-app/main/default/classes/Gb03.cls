public class Gb03 {
  public static void m() {
    List<AggregateResult> l = [SELECT convertCurrency(MAX(AnnualRevenue)) f FROM Account];
  }
}

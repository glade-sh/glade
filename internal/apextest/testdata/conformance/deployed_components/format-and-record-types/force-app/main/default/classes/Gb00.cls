public class Gb00 {
  public static void m() {
    List<AggregateResult> l = [SELECT FORMAT(MAX(AnnualRevenue)) f FROM Account];
  }
}

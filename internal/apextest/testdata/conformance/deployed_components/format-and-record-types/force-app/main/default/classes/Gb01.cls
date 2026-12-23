public class Gb01 {
  public static void m() {
    List<AggregateResult> l = [SELECT FORMAT(MAX(AnnualRevenue)) FROM Account];
  }
}

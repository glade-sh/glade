public class Ga053 {
  public static void m() {
    List<SObject> l = [SELECT toLabel(AnnualRevenue) FROM Account];
  }
}

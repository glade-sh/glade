public class Ga054 {
  public static void m() {
    List<SObject> l = [SELECT toLabel(BillingAddress) FROM Account];
  }
}

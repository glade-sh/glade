public class Nb02 {
  public static void m() {
    List<AggregateResult> l = [SELECT toLabel(max(Industry)) f FROM Account];
  }
}

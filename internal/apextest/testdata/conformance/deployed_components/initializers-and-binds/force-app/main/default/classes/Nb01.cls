public class Nb01 {
  public static void m() {
    List<AggregateResult> l = [SELECT toLabel(MAX(Industry)) FROM Account];
  }
}

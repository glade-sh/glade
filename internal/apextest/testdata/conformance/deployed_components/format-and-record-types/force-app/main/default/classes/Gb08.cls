public class Gb08 {
  public static void m() {
    List<AggregateResult> l = [SELECT toLabel(MAX(Industry)) f FROM Account];
  }
}

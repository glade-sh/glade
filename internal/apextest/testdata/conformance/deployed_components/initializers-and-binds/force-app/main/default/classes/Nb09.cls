public class Nb09 {
  public static void m() {
    List<AggregateResult> l = [SELECT COUNT(Id) FROM Account GROUP BY toLabel(MAX(Industry))];
  }
}

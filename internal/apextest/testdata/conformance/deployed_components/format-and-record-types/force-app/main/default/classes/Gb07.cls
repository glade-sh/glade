public class Gb07 {
  public static void m() {
    AggregateResult a = [SELECT FORMAT(MIN(CreatedDate)) f FROM Account];
  }
}

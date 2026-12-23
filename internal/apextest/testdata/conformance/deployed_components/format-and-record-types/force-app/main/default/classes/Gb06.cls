public class Gb06 {
  public static void m() {
    Account a = [SELECT FORMAT(MIN(CreatedDate)) f FROM Account];
  }
}

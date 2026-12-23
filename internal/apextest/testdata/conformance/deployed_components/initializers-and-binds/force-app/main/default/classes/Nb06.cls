public class Nb06 {
  public static void m() {
    List<Account> l = [SELECT FORMAT(toLabel(Industry)) f FROM Account];
  }
}

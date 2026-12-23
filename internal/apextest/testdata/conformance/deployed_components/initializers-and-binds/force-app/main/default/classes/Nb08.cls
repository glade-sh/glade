public class Nb08 {
  public static void m() {
    List<Account> l = [SELECT Id FROM Account WHERE toLabel(MAX(Industry)) = 'x'];
  }
}

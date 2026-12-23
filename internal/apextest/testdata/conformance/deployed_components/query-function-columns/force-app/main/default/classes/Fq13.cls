public class Fq13 {
  public static void m() {
    List<Account> l = [SELECT Id FROM Account WHERE toLabel(Industry) = 'x'];
  }
}

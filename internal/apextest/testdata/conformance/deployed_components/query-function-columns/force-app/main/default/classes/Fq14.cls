public class Fq14 {
  public static void m() {
    List<Account> l = [SELECT Id FROM Account WHERE toLabel(Phone) = 'x'];
  }
}

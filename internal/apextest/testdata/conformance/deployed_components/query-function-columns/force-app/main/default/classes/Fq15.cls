public class Fq15 {
  public static void m() {
    List<Contact> l = [SELECT Id FROM Contact WHERE toLabel(Account.Phone) = 'x'];
  }
}

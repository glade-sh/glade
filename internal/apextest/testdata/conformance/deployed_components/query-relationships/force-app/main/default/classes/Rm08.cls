public class Rm08 {
  public static void m() {
    List<Account> l = [SELECT Id, (SELECT Id FROM Account.Quotes) FROM Account];
  }
}

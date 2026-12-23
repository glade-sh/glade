public class Rl00 {
  public static void m() {
    List<Account> l = [SELECT Id, (SELECT Id FROM Quotes) FROM Account];
  }
}

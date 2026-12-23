public class Rl10 {
  public static void m() {
    List<Account> l = [SELECT Id, (SELECT Id FROM Opportunities) FROM Account];
  }
}

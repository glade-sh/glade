public class Rl07 {
  public static void m() {
    List<Account> l = [SELECT Id, (SELECT Id FROM Shares) FROM Account];
  }
}

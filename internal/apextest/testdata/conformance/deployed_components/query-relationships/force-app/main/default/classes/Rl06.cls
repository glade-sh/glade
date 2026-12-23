public class Rl06 {
  public static void m() {
    List<Account> l = [SELECT Id, (SELECT Id FROM Histories) FROM Account];
  }
}

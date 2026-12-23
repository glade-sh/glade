public class Rl08 {
  public static void m() {
    List<Account> l = [SELECT Id, (SELECT Id FROM Feeds) FROM Account];
  }
}

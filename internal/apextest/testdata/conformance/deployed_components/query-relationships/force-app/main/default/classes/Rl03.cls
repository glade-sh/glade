public class Rl03 {
  public static void m() {
    List<Account> l = [SELECT Id, (SELECT Id FROM Zork) FROM Account];
  }
}

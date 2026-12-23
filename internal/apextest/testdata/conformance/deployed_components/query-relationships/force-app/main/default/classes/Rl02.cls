public class Rl02 {
  public static void m() {
    List<Account> l = [SELECT Id, (SELECT Id FROM Zorks__r) FROM Account];
  }
}

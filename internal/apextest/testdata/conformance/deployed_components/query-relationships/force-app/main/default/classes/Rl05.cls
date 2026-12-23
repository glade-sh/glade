public class Rl05 {
  public static void m() {
    List<Account> l = [SELECT Id, (SELECT Id FROM ActivityHistories) FROM Account];
  }
}

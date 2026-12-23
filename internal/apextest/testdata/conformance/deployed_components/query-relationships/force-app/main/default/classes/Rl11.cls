public class Rl11 {
  public static void m() {
    List<Account> l = [SELECT Id, (SELECT Id FROM Assets) FROM Account];
  }
}

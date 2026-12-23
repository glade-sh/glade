public class Rl01 {
  public static void m() {
    List<Account> l = [SELECT Id, (SELECT Id FROM AccountContactRelations) FROM Account];
  }
}

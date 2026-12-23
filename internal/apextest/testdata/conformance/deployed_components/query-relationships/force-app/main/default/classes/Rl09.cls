public class Rl09 {
  public static void m() {
    List<Account> l = [SELECT Id, (SELECT Id FROM AccountTeamMembers) FROM Account];
  }
}
